// 工具：用 Ed25519 私钥对发布校验文件签名（私钥只从环境变量读取，不落盘、不提交）。
// 用法：
//
//	UPDATE_SIGNING_KEY=<base64 32-byte seed> go run ./tools/sign-update -in bin/SHA256SUMS.txt -out bin/SHA256SUMS.txt.sig
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"flag"
	"fmt"
	"os"
)

func main() {
	input := flag.String("in", "bin/SHA256SUMS.txt", "需要签名的文件")
	output := flag.String("out", "bin/SHA256SUMS.txt.sig", "签名输出文件")
	flag.Parse()

	seedBase64 := os.Getenv("UPDATE_SIGNING_KEY")
	if seedBase64 == "" {
		fmt.Fprintln(os.Stderr, "缺少 UPDATE_SIGNING_KEY 环境变量")
		os.Exit(2)
	}
	seed, err := base64.StdEncoding.DecodeString(seedBase64)
	if err != nil || len(seed) != ed25519.SeedSize {
		fmt.Fprintln(os.Stderr, "UPDATE_SIGNING_KEY 必须是 base64 编码的 32 字节种子")
		os.Exit(2)
	}
	data, err := os.ReadFile(*input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取输入失败: %v\n", err)
		os.Exit(1)
	}
	key := ed25519.NewKeyFromSeed(seed)
	signature := ed25519.Sign(key, data)
	if err := os.WriteFile(*output, []byte(base64.StdEncoding.EncodeToString(signature)), 0o600); err != nil {
		fmt.Fprintf(os.Stderr, "写入签名失败: %v\n", err)
		os.Exit(1)
	}
	publicKey := key.Public().(ed25519.PublicKey)
	fmt.Printf("已签名 %s -> %s\n公钥(base64): %s\n", *input, *output, base64.StdEncoding.EncodeToString(publicKey))
}
