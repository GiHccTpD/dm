/*
 * Copyright (c) 2000-2018, 达梦数据库有限公司.
 * All rights reserved.
 */

package security

import "testing"

func TestDarwinThirdPartCipherBindingsCompile(t *testing.T) {
	_ = initThirdPartCipher
	_ = cipherGetCount
	_ = cipherGetInfo
	_ = cipherEncryptInit
	_ = cipherGetCipherTextSize
	_ = cipherEncrypt
	_ = cipherClean
	_ = cipherDecryptInit
	_ = cipherDecrypt
}
