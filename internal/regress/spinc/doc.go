// Package spinc holds what the P1 disagreement detector knows about Spin
// Tools' compiler, spinc, as a second opinion on OpenSpin's output: the kinds
// of difference a leg can show, the classes the known differences have been
// adjudicated into, the committed baseline that assigns every disagreeing
// leg to its classes, and the comparison of a run's observations with it.
//
// A leg is one compile of one top: the default compile or the unused-method
// compile. It is identified by the top's committed path and a leg label. An
// observation is the leg's outcome set against OpenSpin's golden; a baseline
// entry says that a leg disagrees and why.
package spinc
