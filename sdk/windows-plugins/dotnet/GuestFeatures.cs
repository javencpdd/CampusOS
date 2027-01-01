using Wasmtime;

namespace CampusOS.Wasm;

// Compile this policy only into the authoring CLI and the restricted worker.
// Runtime limits, fuel and instantiation stay in the worker.
internal static class GuestFeatures
{
    internal static Config Create() => new Config()
        .WithWasmThreads(false).WithMemory64(false).WithMultiMemory(false).WithComponentModel(false)
        .WithRelaxedSIMD(false, false).WithSIMD(false).WithExceptions(false).WithGc(false)
        .WithFunctionReferences(false).WithTailCalls(false);
}
