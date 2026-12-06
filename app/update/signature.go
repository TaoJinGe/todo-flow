package update

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"os"
)

// PublicKeyBase64 由构建时注入：-X github.com/TaoJinGe/todo-flow/app/update.PublicKeyBase64=<base64 ed25519 public key>。
// 为空表示当前构建未配置发布签名公钥，客户端不会声称已验签。
var PublicKeyBase64 = ""

// SignatureAvailable 报告当前构建是否配置了签名公钥。
func SignatureAvailable() bool {
	return PublicKeyBase64 != ""
}

// VerifyDetached 校验分离式 Ed25519 签名（签名文件内容为 base64 编码的 64 字节签名）。
func VerifyDetached(data, signatureBase64 string) error {
	if !SignatureAvailable() {
		return fmt.Errorf("未配置更新签名公钥")
	}
	publicKey, err := base64.StdEncoding.DecodeString(PublicKeyBase64)
	if err != nil || len(publicKey) != ed25519.PublicKeySize {
		return fmt.Errorf("签名公钥无效")
	}
	signature, err := base64.StdEncoding.DecodeString(signatureBase64)
	if err != nil || len(signature) != ed25519.SignatureSize {
		return fmt.Errorf("签名格式无效")
	}
	if !ed25519.Verify(ed25519.PublicKey(publicKey), []byte(data), signature) {
		return fmt.Errorf("签名校验失败：文件可能被篡改")
	}
	return nil
}

// VerifyFile 校验文件与其同目录 .sig 签名文件。
func VerifyFile(path, signaturePath string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	signature, err := os.ReadFile(signaturePath)
	if err != nil {
		return fmt.Errorf("缺少签名文件: %w", err)
	}
	return VerifyDetached(string(data), string(signature))
}
