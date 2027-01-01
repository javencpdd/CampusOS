namespace CampusOS.Client.Protocol;

// Fixed self-test module. The module has no imports. It exports [4,4] memory
// pages and campusos_step(i32 length) -> i32 { local.get 0 }. The standard
// worker loads it with all the same controls as a user program.
public static class IsolationProbe
{
    public static byte[] Echo() => Convert.FromHexString(
        "0061736D0100000001060160017F017F03020100050401010404071A02066D656D6F727902000D63616D7075736F735F737465700000" +
        "0A0601040020000B");
}
