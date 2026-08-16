package rot47

// ROT47 把可打印 ASCII（33-126）循环平移 47 位，字母数字符号一起转，且是自反的：
// 同一个函数加密再跑一次就还原。非可打印字符原样不动。
func ROT47(s string) string {
	out := []rune(s)
	for i, r := range out {
		if r >= 33 && r <= 126 {
			out[i] = rune(33 + ((int(r) - 33 + 47) % 94))
		}
	}
	return string(out)
}
