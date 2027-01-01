package bootstrap

// Only test binaries can install a migration prefix or inject faulty DDL.
var RunTestChain = runChain
