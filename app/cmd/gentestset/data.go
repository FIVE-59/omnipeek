package main

import (
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// ---------------------------------------------------------------- SQLite

func genSQLite(path string) (string, string, error) {
	_ = os.Remove(path)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return "", "", err
	}
	defer db.Close()

	stmts := []string{
		`CREATE TABLE files (id INTEGER PRIMARY KEY, name TEXT NOT NULL, size INTEGER, kind TEXT)`,
	}
	if _, err := db.Exec(stmts[0]); err != nil {
		return "", "", err
	}
	tx, err := db.Begin()
	if err != nil {
		return "", "", err
	}
	stmt, err := tx.Prepare(`INSERT INTO files (name, size, kind) VALUES (?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		return "", "", err
	}
	kinds := []string{"image", "docx", "pdf", "archive", "text", "sqlite", "font", "model"}
	for i := 1; i <= 20; i++ {
		if _, err := stmt.Exec(fmt.Sprintf("sample-%02d", i), i*1024, kinds[(i-1)%len(kinds)]); err != nil {
			stmt.Close()
			tx.Rollback()
			return "", "", err
		}
	}
	stmt.Close()
	if err := tx.Commit(); err != nil {
		return "", "", err
	}
	return "ok", "SQLite 数据库（1 张表 20 行）", nil
}

// ---------------------------------------------------------------- DBF

func genDBF(path string) (string, string, error) {
	type field struct {
		name string
		typ  byte
		len  int
		dec  int
	}
	fields := []field{
		{"NAME", 'C', 20, 0},
		{"QTY", 'N', 6, 0},
		{"PRICE", 'N', 8, 2},
	}
	headerLen := 32 + 32*len(fields) + 1
	recordLen := 1
	for _, f := range fields {
		recordLen += f.len
	}

	var buf []byte
	header := make([]byte, 32)
	header[0] = 0x03
	header[1], header[2], header[3] = 124, 1, 2 // 2024-01-02
	binary.LittleEndian.PutUint32(header[4:8], 2)
	binary.LittleEndian.PutUint16(header[8:10], uint16(headerLen))
	binary.LittleEndian.PutUint16(header[10:12], uint16(recordLen))
	buf = append(buf, header...)

	for _, f := range fields {
		d := make([]byte, 32)
		copy(d[0:11], f.name)
		d[11] = f.typ
		d[16] = byte(f.len)
		d[17] = byte(f.dec)
		buf = append(buf, d...)
	}
	buf = append(buf, 0x0D)

	records := [][3]string{
		{"张三", "12", "5.50"},
		{"李四", "8", "3.20"},
	}
	for _, rec := range records {
		buf = append(buf, ' ')
		for i, f := range fields {
			v := rec[i]
			if len(v) > f.len {
				v = v[:f.len]
			}
			cell := []byte(v)
			for len(cell) < f.len {
				cell = append(cell, ' ')
			}
			if f.typ == 'N' {
				// 数值右对齐
				pad := f.len - len(v)
				cell = append([]byte(strings.Repeat(" ", pad)), []byte(v)...)
			}
			buf = append(buf, cell...)
		}
	}
	return "ok", "dBASE III 表（3 字段 2 条记录）", writeFile(path, buf)
}

// ---------------------------------------------------------------- CSV / TSV

func genCSV(path, ext string) (string, string, error) {
	delim := ","
	if ext != "csv" {
		delim = "\t"
	}
	var b strings.Builder
	b.WriteString(strings.Join([]string{"名称", "数量", "单价"}, delim) + "\n")
	rows := [][3]string{
		{"苹果", "12", "5.50"},
		{"香蕉", "8", "3.20"},
		{"橙子", "20", "4.80"},
		{"葡萄", "15", "8.90"},
		{"西瓜", "3", "25.00"},
		{"草莓", "30", "12.50"},
		{"芒果", "6", "15.00"},
		{"猕猴桃", "11", "6.80"},
	}
	for _, r := range rows {
		b.WriteString(strings.Join(r[:], delim) + "\n")
	}
	note := "CSV（表头 + 8 行 × 3 列）"
	if delim == "\t" {
		note = "TSV（表头 + 8 行 × 3 列）"
	}
	return "ok", note, writeFile(path, []byte(b.String()))
}

// ---------------------------------------------------------------- EML / MBOX

const emlSample = `From: 张三 <zhangsan@example.com>
To: 李四 <lisi@example.com>
Subject: =?UTF-8?B?T21uaVBlZWsg5rWL6K+V6YKu5Lu2?=
Date: Tue, 02 Jan 2024 03:04:05 +0800
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary="OmniPeekBoundary"

--OmniPeekBoundary
Content-Type: text/plain; charset="utf-8"
Content-Transfer-Encoding: 8bit

你好，李四：

这是一封用于测试预览器的中文邮件，包含一个附件。
正文里有 English、数字 123 和换行。

此致
张三
--OmniPeekBoundary
Content-Type: application/octet-stream; name="=?UTF-8?B?5rWL6K+V6ZmE5Lu2LmJpbg==?="
Content-Disposition: attachment; filename="=?UTF-8?B?5rWL6K+V6ZmE5Lu2LmJpbg==?="
Content-Transfer-Encoding: base64

T21uaVBlZWsgYXR0YWNobWVudCBzYW1wbGUgYnl0ZXMuCg==

--OmniPeekBoundary--
`

func genEML(path, ext string) (string, string, error) {
	data := []byte(emlSample)
	if ext == "emlx" {
		// .emlx 第一行是字节数，后面才是 RFC822。
		data = append([]byte(fmt.Sprintf("%d\n", len(emlSample))), data...)
	}
	return "ok", "RFC822 邮件（中文主题 + 附件）", writeFile(path, data)
}

func genMBox(path string) (string, string, error) {
	msg := func(subject, body string) string {
		return "From sender@example.com Mon Jan  1 00:00:00 2024\n" +
			"From: 发件人 <sender@example.com>\n" +
			"To: 收件人 <receiver@example.com>\n" +
			"Subject: =?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(subject)) + "?=\n" +
			"Date: Mon, 01 Jan 2024 00:00:00 +0800\n" +
			"MIME-Version: 1.0\n" +
			"Content-Type: text/plain; charset=\"utf-8\"\n" +
			"Content-Transfer-Encoding: 8bit\n\n" +
			body + "\n"
	}
	data := msg("OmniPeek mbox 第一封", "这是第一封邮件，正文包含中文。\n")
	data += msg("OmniPeek mbox 第二封", "这是第二封邮件，用于验证多封列表。\n")
	return "ok", "mbox（2 封邮件）", writeFile(path, []byte(data))
}

// ---------------------------------------------------------------- torrent

func bstr(s string) string { return fmt.Sprintf("%d:%s", len(s), s) }
func bint(n int64) string  { return fmt.Sprintf("i%de", n) }

func genTorrent(path string) (string, string, error) {
	var b strings.Builder
	b.WriteString("d")
	b.WriteString(bstr("announce") + bstr("http://tracker.example.com/announce"))
	b.WriteString(bstr("comment") + bstr("OmniPeek 种子样本"))
	b.WriteString(bstr("created by") + bstr("gentestset"))
	b.WriteString(bstr("info") + "d")
	b.WriteString(bstr("length") + bint(1048576))
	b.WriteString(bstr("name") + bstr("sample.bin"))
	b.WriteString(bstr("piece length") + bint(16384))
	b.WriteString(bstr("pieces") + bstr(strings.Repeat("a", 20)))
	b.WriteString("e")
	b.WriteString("e")
	return "ok", "bencode 种子（单文件）", writeFile(path, []byte(b.String()))
}

// ---------------------------------------------------------------- 证书

// testKeyPEM 是固定的 2048 位 RSA 测试私钥，仅用于生成测试证书。
//
// 不在每次运行时新生成密钥：crypto/rsa 的密钥生成会消耗随机源，
// 随机源不可复现就无法保证 testSet 幂等（重复生成结果一致）。
const testKeyPEM = `-----BEGIN RSA PRIVATE KEY-----
MIIEogIBAAKCAQEAuubjXn2s/JfefWTNljujYlVdtFIPUnRueBvCCjUiTYFiHxfm
KdYZRGQxkeF7qmOc0dhzUYxddTUd3m4mtsSJs59auFst+6oqtI7tLpAZ8mbexuZB
hKJEeRtd40RXWtlrvwPi9kFeE1CdabEqaykXimhT2A1etHJq+MeBnNoTg5aRx1iU
9BeXxzMzbNQg6MzvQI/oMj6cQ/DevEV3DMnn/2hKMR9wI2BmLrlDFcLZISvyXn/a
PHEAAL62gSe49EpNdbOs81qNQjKaRt765E49/iHHlgeV9MgucqmIyrGErhUAhWeM
qlDRbV8DT5Zjw8vJfLpZY9iESgKVnQqS/7+9qQIDAQABAoIBABYka2m9jC8X/j5Z
y7dm1QToeyOf7dEaxR71SZLfAkjaBq9gq/O8jx1t8fzH5gLk2TvNH7WuDOu+rA1h
fF7+asKSeEjLWJJuRwVBbN0C1RLFgtK1OFbdHdfr2Ol8pmK3dmSDXTHybZGZOoTp
KHmDPUGNpD0+MZWW0TssRkaNrsPRxhpUWtFSrsLUM5rl8rAQ6mij8CY4PnPhFYBc
Q+Bry51mlooB20AInlW64tx1JPnAzayqScvtNbfZJxO+jzd7yzh3fM9I7H+35qRN
2rX8EZ1L9N3jrmoYir4VOqxyoX8H9c0oF5/1nw2e1HO1bQPqCrEh968YixKiwWzu
GTUiXx8CgYEA2JD3+g8HBH/BOOL9giqSukkZ4E9PvZDGY7iLwrUY5WYUYoWGAT9U
EANYm1cQKvgcXN3Apof4tuHBxgnpefTpyU5p66/mS45+TGXunebHLItIO6du3l4l
3nnixZ79B+UQc6oZEMxsvzEDu6/gBt9+HwKMhv6pPZX50bJ0Tvn5LRcCgYEA3O8k
jX8uaYUJwwsU0DvK0qdAMcnk9i7PR0iI3uGaIyyeL/VPyYjQRBbcmAzGg+H4NZED
qJg1CNRJ7QYLupHVLk1kMHl5/Wr0dhkE1p5KMAdyWvqsd+TVgyETGb5rms5unwJn
Y/GiDMbEDSb75LVtI8JLYb0m5U8hDuIOs80Ioz8CgYBgj3rRtwOVAPWBTMxlzl+v
ycpM1nAigLvEWNOQFDkuh25NY2WVhswPe751PMOLtSbITWOJnRTLTiudBmxgoU/g
HyNhIAPZ6oXrwIM9SlnCRbQGTShE48uUv9nZ7YK6k2rbd5tHfy55rPwSImAMEHhm
kTdhNYj2WbmSwzPSxuhQLwKBgBUhWiGeVFYLP0/EM41m6pMTI/SfFqLk/zYWHeET
Oqa6kbaMg8EGsMSSWy6/qgzbA947rFnnlMrvYtKkjWKeqADxre9k7uHp5M+WvPu5
z+agD7Pb3brpy/Hqq+T+bVQ1Aid7F2Bbr+AA8qc/X0AUigetgYArkxjDZKoDvNw9
c+IJAoGANyghswww2gtULsmfVQ7NUuEEAF+AhnnqRtTs2vklCiUerdogGoXXege1
FCAKvFwOLvx3sz61A4IOgSBsWSilYmpEqWs3iZXo1MS4phN/vZuGNJu14wdIc2To
quetKINtUjcdmZLpymnbD6d1P/GWqK4/okOGnShaqc/PXj2Rq5Q=
-----END RSA PRIVATE KEY-----`

func genCert(ext, path string) (string, string, error) {
	switch ext {
	case "p12", "pfx":
		return "error", "预览器按设计暂不支持 PKCS#12（需要密码）", writeFile(path, placeholder(ext, "PKCS#12 需要密码，预览器只提示"))
	}

	block, _ := pem.Decode([]byte(testKeyPEM))
	if block == nil {
		return "", "", fmt.Errorf("内置测试私钥解析失败")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return "", "", err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(0x0BEEF12345),
		Subject: pkix.Name{
			CommonName:   "OmniPeek Test CA",
			Organization: []string{"OmniPeek"},
			Country:      []string{"CN"},
		},
		NotBefore:             time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:              time.Date(2034, 1, 1, 0, 0, 0, 0, time.UTC),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              []string{"omnip.test", "localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return "", "", err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	switch ext {
	case "pem":
		return "ok", "PEM 证书 + 私钥", writeFile(path, append(certPEM, keyPEM...))
	case "crt", "cer":
		return "ok", "PEM 证书", writeFile(path, certPEM)
	case "key":
		return "ok", "PEM 私钥", writeFile(path, keyPEM)
	case "der":
		return "ok", "DER 证书（自签）", writeFile(path, der)
	}
	return skipWithPlaceholder(path, ext, "未知证书格式")
}
