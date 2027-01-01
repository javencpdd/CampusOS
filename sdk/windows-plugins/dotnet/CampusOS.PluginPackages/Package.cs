using System.Buffers.Binary;
using System.Security.Cryptography;
using System.Text.Json;

namespace CampusOS.PluginPackages;

public sealed class Package
{
    private sealed record Signature(string Algorithm, byte[] PublicKey, byte[] Value);
    private readonly byte[] _manifest;
    private readonly byte[] _module;
    private readonly byte[] _archive;

    public const int Maximum = 8 << 20;
    public string Digest { get; }
    public string? Fingerprint { get; }
    public Manifest Manifest => Manifest.Parse(_manifest);
    public ReadOnlyMemory<byte> Module => _module;
    internal byte[] Bytes => _archive;

    private Package(byte[] archive, byte[] manifest, byte[] module, string? fingerprint)
    {
        _archive = archive;
        _manifest = manifest;
        _module = module;
        Fingerprint = fingerprint;
        Digest = Hash(archive);
    }

    public static async Task<Package> ReadFileAsync(string path, bool development, CancellationToken ct)
    {
        if (!Path.GetExtension(path).Equals(".cosuser", StringComparison.OrdinalIgnoreCase)) throw Invalid();
        await using var stream = new FileStream(path, FileMode.Open, FileAccess.Read, FileShare.Read, 65536, true);
        if (stream.Length is <= 0 or > Maximum) throw Invalid();
        var bytes = new byte[stream.Length];
        await stream.ReadExactlyAsync(bytes, ct);
        ct.ThrowIfCancellationRequested();
        return Read(bytes, development);
    }

    public static Package Read(ReadOnlySpan<byte> data, bool development)
    {
        if (data.Length is <= 0 or > Maximum) throw Invalid();
        var archive = data.ToArray();
        var parts = Envelope.Read(archive);
        Check(parts[0], parts[1]);
        if (parts.Length == 2)
        {
            if (!development) throw new UnauthorizedAccessException("Unsigned plugin requires local development mode.");
            return new Package(archive, parts[0], parts[1], null);
        }
        var proof = JsonSerializer.Deserialize<Signature>(parts[2], Manifest.Json) ?? throw Invalid();
        if (proof.Algorithm != "ES256" || proof.Value.Length != 64 || proof.PublicKey.Length != 91) throw Invalid();
        using var verifier = ECDsa.Create();
        verifier.ImportSubjectPublicKeyInfo(proof.PublicKey, out int consumed);
        if (consumed != proof.PublicKey.Length || !proof.PublicKey.AsSpan().SequenceEqual(verifier.ExportSubjectPublicKeyInfo()) ||
            !P256(verifier) || !verifier.VerifyData(Signed(parts[0], parts[1]), proof.Value, HashAlgorithmName.SHA256,
                DSASignatureFormat.IeeeP1363FixedFieldConcatenation))
            throw new CryptographicException("Invalid personal publisher signature.");
        return new Package(archive, parts[0], parts[1], Hash(proof.PublicKey));
    }

    public static byte[] Build(byte[] manifest, byte[] module, ECDsa? signer = null)
    {
        Check(manifest, module);
        if (signer == null) return Envelope.Write([manifest, module]);
        if (!P256(signer)) throw Invalid();
        var signature = signer.SignData(Signed(manifest, module), HashAlgorithmName.SHA256,
            DSASignatureFormat.IeeeP1363FixedFieldConcatenation);
        var proof = new Signature("ES256", signer.ExportSubjectPublicKeyInfo(), signature);
        return Envelope.Write([manifest, module, JsonSerializer.SerializeToUtf8Bytes(proof, Manifest.Json)]);
    }

    private static void Check(byte[] manifest, byte[] module)
    {
        Manifest.Parse(manifest);
        if (module.Length is < 8 or > Maximum || !module.AsSpan(0, 8).SequenceEqual("\0asm\u0001\0\0\0"u8))
            throw Invalid();
    }

    private static byte[] Signed(ReadOnlySpan<byte> manifest, ReadOnlySpan<byte> module)
    {
        var prefix = "CampusOS Windows user plugin v1\0"u8;
        var input = new byte[prefix.Length + 4 + manifest.Length + 32];
        prefix.CopyTo(input);
        BinaryPrimitives.WriteInt32LittleEndian(input.AsSpan(prefix.Length), manifest.Length);
        manifest.CopyTo(input.AsSpan(prefix.Length + 4));
        SHA256.HashData(module, input.AsSpan(input.Length - 32));
        return input;
    }

    private static bool P256(ECDsa key) =>
        key.KeySize == 256 && key.ExportParameters(false).Curve.Oid.Value == ECCurve.NamedCurves.nistP256.Oid.Value;

    public static string Hash(ReadOnlySpan<byte> bytes) => Convert.ToHexStringLower(SHA256.HashData(bytes));
    private static InvalidDataException Invalid() => new("Invalid personal plugin package.");
}
