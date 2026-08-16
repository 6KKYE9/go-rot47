# go-rot47

ROT47 是 ROT13 的"加强版"：不只是字母，连数字和符号一起在可打印 ASCII（33–126）里循环平移 47 位。好处是密码、标点都一起打乱，看着更"加密"；而且它是自反的——加密函数再跑一次就还原，不用单独写解密。

非可打印字符（换行、控制符）原样不动，所以多行文本逐行喂进去没问题。

## 装

```bash
go build -o rot47 ./cmd/rot47
```

## 用

```bash
echo "Hello, World!" | ./rot47
# 一堆看不懂的符号

echo "Hello, World!" | ./rot47 | ./rot47
# 还原成 Hello, World!
```

## 当库用

```go
import "rot47"

rot47.ROT47("user:pass123")   // 加密
rot47.ROT47(enc)              // 还原
```

提醒一句：这只是混淆，不是真加密，别拿来藏真密码。

## License

MIT
