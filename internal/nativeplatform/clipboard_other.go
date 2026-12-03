//go:build !linux && !windows && !darwin

// 中文导读：平台原生操作——clipboard_other。
package nativeplatform

// Ports packages/tui/src/native-platform.ts (getNativePlatformHelper returns undefined on platforms with no helper).

func platformClipboard() *NativeClipboard { return nil }
