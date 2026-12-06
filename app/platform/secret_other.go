//go:build !windows

package platform

// 非 Windows 平台没有 DPAPI：使用受限权限文件保存（0600）。
// 这是平台限制，会在文档中如实说明；数据文件不会提交到版本库。
func dpapiProtect(data []byte) ([]byte, error) {
	out := make([]byte, len(data))
	copy(out, data)
	return out, nil
}

func dpapiUnprotect(data []byte) ([]byte, error) {
	out := make([]byte, len(data))
	copy(out, data)
	return out, nil
}
