//go:build !linux

// 中文导读：pig-bolt piglet 的编译运行时扩展：inuse_other。
package boltruntime

// inUse reports whether a running process executes a file inside dir. Without /proc the store cannot tell, so it relies on the recency of use.
func inUse(string) bool { return false }
