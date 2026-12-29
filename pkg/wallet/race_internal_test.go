//go:build race

package wallet

// raceOn reports the race detector, which slows the code it checks many
// times over, so wall-clock targets such as O12.1's are read without it.
const raceOn = true
