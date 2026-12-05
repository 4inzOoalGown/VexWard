package minertrap

// PoolsSHA256 is the SHA-256 of miner-pools.txt as this version ships it
// (TestPoolsSHA256 keeps the two in step: change the list, then this). vexward
// install puts in place only a list next to vexward.exe that matches it: that
// folder is the person's (install.ps1's download folder) and a list of
// their making would send any name they like (github.com, a bank) to the
// trap for the whole PC. A hash isn't the pools' names, so it doesn't look
// like a miner to antivirus engines (see PoolsFileName).
const PoolsSHA256 = "04b21f0a05db8a5d22b9b01449ac3c18093aaabbaa48130cd2066dd493a99f41"
