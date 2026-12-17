package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"strings"
)

func genText(path, ext string) (string, string, error) {
	return "ok", "UTF-8 文本/源码样本", writeFile(path, []byte(textOf(ext, "sample."+ext)))
}

func genLottie(path, ext string) (string, string, error) {
	animation := `{
  "v": "5.7.4",
  "fr": 30,
  "ip": 0,
  "op": 60,
  "w": 200,
  "h": 200,
  "nm": "OmniPeek 方形图层",
  "ddd": 0,
  "assets": [],
  "layers": [
    {
      "ddd": 0,
      "ind": 1,
      "ty": 4,
      "nm": "方形",
      "sr": 1,
      "ks": {
        "o": {"a": 0, "k": 100},
        "r": {"a": 0, "k": 0},
        "p": {"a": 0, "k": [100, 100, 0]},
        "a": {"a": 0, "k": [0, 0, 0]},
        "s": {"a": 0, "k": [100, 100, 100]}
      },
      "shapes": [
        {
          "ty": "gr",
          "it": [
            {"ty": "rc", "d": 1, "s": {"a": 0, "k": [120, 120]}, "p": {"a": 0, "k": [0, 0]}, "r": {"a": 0, "k": 12}},
            {"ty": "fl", "c": {"a": 0, "k": [0.13, 0.42, 1, 1]}, "o": {"a": 0, "k": 100}},
            {"ty": "tr", "p": {"a": 0, "k": [0, 0]}, "a": {"a": 0, "k": [0, 0]}, "s": {"a": 0, "k": [100, 100]}, "r": {"a": 0, "k": 0}, "o": {"a": 0, "k": 100}}
          ]
        }
      ],
      "ip": 0,
      "op": 60,
      "st": 0,
      "bm": 0
    }
  ],
  "markers": []
}`
	if ext == "tgs" {
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		if _, err := zw.Write([]byte(animation)); err != nil {
			return "", "", err
		}
		if err := zw.Close(); err != nil {
			return "", "", err
		}
		return "ok", "gzip 后的 Lottie JSON（Telegram 动画）", writeFile(path, buf.Bytes())
	}
	// dotLottie 是 zip 容器，里面放 animations/*.json。
	return "ok", "dotLottie（zip + animations/sample.json）", createZip(path, []zipEntry{
		{Name: "manifest.json", Data: []byte(`{"version":"1.0","animations":[{"id":"sample"}]}`)},
		{Name: "animations/sample.json", Data: []byte(animation)},
	})
}

func genMarkdown(path string) (string, string, error) {
	return "ok", "Markdown：标题/列表/表格/代码块", writeFile(path, []byte(markdownSample))
}

const markdownSample = `# OmniPeek Markdown 样本

这是一段包含 **粗体**、*斜体* 和 ` + "`行内代码`" + ` 的中文段落。

## 列表

1. 第一项
2. 第二项
   - 嵌套项
   - 另一个嵌套项

## 表格

| 格式 | 预览器 | 状态 |
|---|---|---|
| md | markdown | 正常 |
| docx | docx | 正常 |
| zip | archive | 正常 |

## 代码块

` + "```go" + `
package main

import "fmt"

func main() {
	fmt.Println("你好，OmniPeek")
}
` + "```" + `
`

func genStructured(path, ext string) (string, string, error) {
	var body string
	switch ext {
	case "json":
		body = `{
  "name": "OmniPeek",
  "version": "1.0.0",
  "chinese": "结构化预览测试",
  "enabled": true,
  "count": 42,
  "items": [
    {"id": 1, "title": "第一项"},
    {"id": 2, "title": "第二项"}
  ],
  "nested": {"a": [1, 2, 3], "b": null}
}
`
	case "jsonl":
		body = `{"id":1,"name":"张三","score":95}
{"id":2,"name":"李四","score":88}
{"id":3,"name":"王五","score":76}
`
	case "yaml", "yml":
		body = `name: OmniPeek
version: 1.0.0
chinese: 结构化预览测试
enabled: true
items:
  - id: 1
    title: 第一项
  - id: 2
    title: 第二项
nested:
  a: [1, 2, 3]
  b: null
`
	case "xml":
		body = `<?xml version="1.0" encoding="UTF-8"?>
<catalog>
  <book id="1" lang="zh">
    <title>深入理解计算机系统</title>
    <author>Randal E. Bryant</author>
    <price currency="CNY">128.00</price>
  </book>
  <book id="2" lang="zh">
    <title>Go 语言圣经</title>
    <author>Alan A. A. Donovan</author>
    <price currency="CNY">99.00</price>
  </book>
</catalog>
`
	case "xbrl":
		body = `<?xml version="1.0" encoding="UTF-8"?>
<xbrl xmlns="http://www.xbrl.org/2003/instance" xmlns:us-gaap="http://fasb.org/us-gaap/2023">
  <context id="FY2023"><entity><identifier scheme="http://www.sec.gov/CIK">0000320193</identifier></entity>
    <period><startDate>2023-01-01</startDate><endDate>2023-12-31</endDate></period></context>
  <us-gaap:Revenues contextRef="FY2023" unitRef="CNY" decimals="-3">123456000</us-gaap:Revenues>
</xbrl>
`
	case "cda":
		body = `<?xml version="1.0" encoding="UTF-8"?>
<ClinicalDocument xmlns="urn:hl7-org:v3">
  <realmCode code="CN"/>
  <typeId root="2.16.840.1.113883.1.3" extension="POCD_HD000040"/>
  <title>OmniPeek 医疗文档样本</title>
  <recordTarget><patientRole><id extension="P12345"/><patient><name>张三</name></patient></patientRole></recordTarget>
  <component><structuredBody><component><section><title>主诉</title><text>反复头痛三天</text></section></component></structuredBody></component>
</ClinicalDocument>
`
	default:
		body = "# OmniPeek 结构化样本\nkey: value\n"
	}
	return "ok", "合法 " + strings.ToUpper(ext) + " 结构", writeFile(path, []byte(body))
}

func genJSONL(path string) (string, string, error) {
	return "ok", "JSON Lines（每行一条）", writeFile(path, []byte(`{"id":1,"name":"张三","city":"上海","score":95}
{"id":2,"name":"李四","city":"北京","score":88}
{"id":3,"name":"王五","city":"深圳","score":76}
{"id":4,"name":"赵六","city":"杭州","score":91}
`))
}

func genXMind(path string) (string, string, error) {
	content := `[
  {
    "id": "sheet-1",
    "title": "示例导图",
    "rootTopic": {
      "id": "root",
      "title": "OmniPeek",
      "children": {
        "attached": [
          {"id": "a", "title": "图片", "children": {"attached": [{"id": "a1", "title": "png / jpg / svg"}]}},
          {"id": "b", "title": "文档", "children": {"attached": [{"id": "b1", "title": "docx / pdf / odf"}]}},
          {"id": "c", "title": "压缩包", "children": {"attached": [{"id": "c1", "title": "zip / 7z / tar"}]}}
        ]
      }
    }
  }
]`
	metadata := `{"creator":{"name":"gentestset","version":"1.0"},"activeSheetId":"sheet-1"}`
	return "ok", "zip + content.json（新版 XMind）", createZip(path, []zipEntry{
		{Name: "content.json", Data: []byte(content)},
		{Name: "metadata.json", Data: []byte(metadata)},
	})
}

func genMermaid(path string) (string, string, error) {
	return "ok", "Mermaid 流程图", writeFile(path, []byte(`graph TD
    A[开始] --> B{文件有效?}
    B -->|是| C[选择预览器]
    B -->|否| D[显示错误]
    C --> E[渲染结果]
    D --> E
    E --> F[结束]
`))
}

func genGraphviz(path string) (string, string, error) {
	return "ok", "Graphviz DOT 图", writeFile(path, []byte(`digraph OmniPeek {
    rankdir=LR;
    node [shape=box, style="rounded,filled", fillcolor="#e8f0fe", fontname="Microsoft YaHei"];
    start [label="开始"];
    check [label="解析文件"];
    image [label="图片预览"];
    doc [label="文档预览"];
    done [label="完成"];
    start -> check;
    check -> image [label="image"];
    check -> doc [label="doc"];
    image -> done;
    doc -> done;
}
`))
}

// textOf 为文本类扩展名提供一段有代表性的内容；未列出的走通用源码模板。
func textOf(ext, name string) string {
	ext = strings.ToLower(ext)
	switch ext {
	case "txt", "text":
		return "OmniPeek 纯文本样本\n\n这是第一段中文正文。\n这是第二段，包含 English、数字 123 和标点符号。\n\n\t这一行有制表符缩进。\n    这一行有四个空格缩进。\n"
	case "log":
		return `2024-01-02 03:04:05 INFO  OmniPeek 启动，版本 1.0.0
2024-01-02 03:04:06 DEBUG 加载预览器 registry
2024-01-02 03:04:07 INFO  打开文件 D:\code\OmniPeek\testSet\03-文本代码\sample.log
2024-01-02 03:04:08 WARN  示例警告：这是一个测试日志
2024-01-02 03:04:09 ERROR 演示错误行（并非真实故障）
`
	case "diff", "patch", "rej":
		return `--- a/hello.go
+++ b/hello.go
@@ -1,4 +1,5 @@
 package main
 
-import "fmt"
+import (
+	"fmt"
+)
 
 func main() { fmt.Println("你好") }
`
	case "ini", "cfg", "conf", "config", "properties", "resource", "resources", "pf", "desktop", "service":
		return `# OmniPeek 配置样本
[general]
name = OmniPeek
language = zh-CN
enabled = true

[preview]
maxSizeMB = 64
highlight = true

; 注释行
注释 = 含中文的配置值
`
	case "hosts":
		return `# OmniPeek hosts 样本
127.0.0.1   localhost
127.0.0.1   omnip.peek
::1         localhost ipv6-localhost
`
	case "env":
		return `# 环境变量样本
OMNIPEEK_HOME=D:\code\OmniPeek
OMNIPEEK_TESTSET=D:\code\OmniPeek\testSet
LANG=zh_CN.UTF-8
`
	case "reg":
		return `Windows Registry Editor Version 5.00

[HKEY_CURRENT_USER\Software\OmniPeek]
"Name"="OmniPeek"
"Chinese"="中文测试"
"Version"=dword:00000001
`
	case "hl7":
		return `MSH|^~\&|OmniPeek|TestHospital|EMR|TestHospital|20240102030405||ORU^R01|MSG00001|P|2.5
PID|1||P12345||张三||19800101|M|||上海市浦东新区
OBX|1|NM|GLU^血糖||5.6|mmol/L|3.9-6.1|N|||F
`
	case "pdb":
		return `HEADER    OMNI PEPTIDE TEST                     02-JAN-24   TEST
TITLE     OMNIPEEK PDB SAMPLE
ATOM      1  N   ALA A   1      11.104  13.207   2.100  1.00 20.00           N
ATOM      2  CA  ALA A   1      11.639  11.856   1.721  1.00 20.00           C
ATOM      3  C   ALA A   1      13.147  11.848   1.829  1.00 20.00           C
TER
END
`
	case "fasta", "fa":
		return ">seq1 OmniPeek 示例序列\nMKTAYIAKQRQISFVKSHFSRQLEERLGLIEVQ\n>seq2 第二段序列\nGGGTTTAAACCCGGGTTTAAACCCGGGTTTAAA\n"
	case "fastq", "fq":
		return "@SEQ1 示例\nACGTACGTACGTACGTACGT\n+\nIIIIIIIIIIIIIIIIIIII\n@SEQ2 第二段\nTTTTGGGGCCCCAAAATTTT\n+\nIIIIIIIIIIIIIIIIIIII\n"
	case "srt":
		return `1
00:00:01,000 --> 00:00:03,000
你好，OmniPeek。

2
00:00:03,500 --> 00:00:06,000
这是一段字幕样本。
`
	case "vtt":
		return `WEBVTT

00:00:01.000 --> 00:00:03.000
你好，OmniPeek。

00:00:03.500 --> 00:00:06.000
这是一段 WebVTT 字幕。
`
	case "ass", "ssa":
		return `[Script Info]
Title: OmniPeek 字幕样本
ScriptType: v4.00+

[V4+ Styles]
Format: Name, Fontname, Fontsize, PrimaryColour
Style: Default,Microsoft YaHei,20,&H00FFFFFF

[Events]
Format: Layer, Start, End, Style, Text
Dialogue: 0,0:00:01.00,0:00:03.00,Default,你好，OmniPeek
`
	case "lrc":
		return `[ti:OmniPeek 样本]
[ar:gentestset]
[00:01.00]你好，OmniPeek
[00:03.50]这是一段 LRC 歌词
`
	case "toml":
		return `# OmniPeek TOML 样本
title = "OmniPeek"
version = "1.0.0"
chinese = "中文值"

[preview]
max_size_mb = 64
highlight = true

[[items]]
id = 1
title = "第一项"

[[items]]
id = 2
title = "第二项"
`
	case "ipynb":
		return `{
 "cells": [
  {"cell_type": "markdown", "metadata": {}, "source": ["# OmniPeek Notebook 样本\n", "这是中文 Markdown 单元格。"]},
  {"cell_type": "code", "execution_count": 1, "metadata": {}, "outputs": [],
   "source": ["print(\"你好，OmniPeek\")"]}
 ],
 "metadata": {"kernelspec": {"display_name": "Python 3", "language": "python", "name": "python3"}},
 "nbformat": 4,
 "nbformat_minor": 5
}
`
	case "ltsv":
		return "time:2024-01-02T03:04:05Z\tlevel:info\tmessage:OmniPeek 启动\n"
	case "psv":
		return "名称|数量|单价\n苹果|12|5.5\n香蕉|8|3.2\n橙子|20|4.8\n"
	case "sql":
		return `-- OmniPeek SQL 样本
CREATE TABLE files (
    id      INTEGER PRIMARY KEY,
    name    TEXT NOT NULL,
    size    INTEGER,
    kind    TEXT
);

INSERT INTO files (name, size, kind) VALUES
    ('sample.png', 10240, 'image'),
    ('sample.docx', 20480, 'docx'),
    ('sample.zip', 40960, 'archive');

SELECT name, kind FROM files WHERE size > 10000 ORDER BY size DESC;
`
	case "graphql", "gql":
		return `type Query {
  file(path: String!): File
  files(kind: FileKind): [File!]!
}

type File {
  path: String!
  name: String!
  size: Int!
  kind: FileKind!
}

enum FileKind { IMAGE DOCX PDF ARCHIVE }
`
	case "proto":
		return `syntax = "proto3";

package omnip.peek.v1;

// 文件预览请求
message PreviewRequest {
  string path = 1;
  string kind = 2;
}

message PreviewResponse {
  string kind = 1;
  bool ok = 2;
}
`
	case "thrift":
		return `namespace go omnip.peek

struct FileInfo {
  1: string path,
  2: i64 size,
  3: string kind
}

service Previewer {
  FileInfo stat(1: string path)
}
`
	case "vcf":
		return `BEGIN:VCARD
VERSION:3.0
FN:张三
N:张;三;;;
ORG:OmniPeek 测试
TEL;TYPE=CELL:+86-138-0000-0000
EMAIL:zhangsan@example.com
END:VCARD
`
	case "ics", "ical":
		return `BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//OmniPeek//Test//CN
BEGIN:VEVENT
UID:omnipetest-1
DTSTAMP:20240102T030405Z
DTSTART:20240103T090000Z
DTEND:20240103T100000Z
SUMMARY:OmniPeek 测试会议
DESCRIPTION:包含中文描述
END:VEVENT
END:VCALENDAR
`
	case "go":
		return `package main

import "fmt"

// 问候 返回一条中文问候，用于验证语法高亮。
func 问候(name string) string {
	return fmt.Sprintf("你好，%s！", name)
}

func main() {
	items := []string{"图片", "文档", "压缩包"}
	for i, it := range items {
		fmt.Println(i, 问候(it))
	}
}
`
	case "py", "pyw":
		return `# -*- coding: utf-8 -*-
"""OmniPeek Python 样本。"""

def greet(name: str) -> str:
    """返回中文问候。"""
    return f"你好，{name}！"


if __name__ == "__main__":
    for item in ["图片", "文档", "压缩包"]:
        print(greet(item))
`
	case "js", "mjs", "cjs", "jsx":
		return `// OmniPeek JavaScript 样本
const items = ["图片", "文档", "压缩包"];

function greet(name) {
  return ` + "`你好，${name}！`" + `;
}

items.forEach((item, i) => {
  console.log(i, greet(item));
});
`
	case "ts", "tsx", "uts":
		return `// OmniPeek TypeScript 样本
interface FileInfo {
  name: string;
  size: number;
  kind: "image" | "doc" | "archive";
}

function describe(file: FileInfo): string {
  return ` + "`${file.name}（${file.kind}，${file.size} 字节）`" + `;
}

const sample: FileInfo = { name: "sample.png", size: 10240, kind: "image" };
console.log(describe(sample));
`
	case "java":
		return `// OmniPeek Java 样本
public class Hello {
    public static String greet(String name) {
        return "你好，" + name + "！";
    }

    public static void main(String[] args) {
        for (String item : new String[]{"图片", "文档", "压缩包"}) {
            System.out.println(greet(item));
        }
    }
}
`
	case "c", "h":
		return `/* OmniPeek C 样本 */
#include <stdio.h>

static const char *greet(const char *name) {
    return name; /* 中文注释：返回名字 */
}

int main(void) {
    const char *items[] = {"图片", "文档", "压缩包"};
    for (int i = 0; i < 3; i++) {
        printf("%d %s\n", i, greet(items[i]));
    }
    return 0;
}
`
	case "cc", "cpp", "cxx", "hpp", "hh", "hxx":
		return `// OmniPeek C++ 样本
#include <iostream>
#include <string>
#include <vector>

int main() {
    std::vector<std::string> items{"图片", "文档", "压缩包"};
    for (const auto &item : items) {
        std::cout << "预览：" << item << std::endl;
    }
    return 0;
}
`
	case "cs":
		return `// OmniPeek C# 样本
using System;

class Program {
    static string Greet(string name) => $"你好，{name}！";

    static void Main() {
        foreach (var item in new[] { "图片", "文档", "压缩包" }) {
            Console.WriteLine(Greet(item));
        }
    }
}
`
	case "rs":
		return `// OmniPeek Rust 样本
fn greet(name: &str) -> String {
    format!("你好，{}！", name)
}

fn main() {
    for item in ["图片", "文档", "压缩包"] {
        println!("{}", greet(item));
    }
}
`
	case "sh", "bash", "zsh":
		return `#!/usr/bin/env bash
# OmniPeek Shell 样本
set -euo pipefail

items=("图片" "文档" "压缩包")
for i in "${!items[@]}"; do
    echo "$i ${items[$i]}"
done
`
	case "fish":
		return `# OmniPeek Fish 样本
set items 图片 文档 压缩包
for item in $items
    echo "预览：$item"
end
`
	case "bat", "cmd":
		return `@echo off
REM OmniPeek 批处理样本
setlocal
set ITEMS=图片 文档 压缩包
for %%i in (%ITEMS%) do echo 预览：%%i
endlocal
`
	case "ps1", "psm1", "psd1", "ps1xml":
		return `# OmniPeek PowerShell 样本
$items = @("图片", "文档", "压缩包")
foreach ($item in $items) {
    Write-Host "预览：$item"
}
`
	case "php":
		return `<?php
// OmniPeek PHP 样本
$items = ["图片", "文档", "压缩包"];
foreach ($items as $i => $item) {
    echo $i . " " . $item . PHP_EOL;
}
`
	case "rb", "rake":
		return `# OmniPeek Ruby 样本
items = %w[图片 文档 压缩包]
items.each_with_index do |item, i|
  puts "#{i} #{item}"
end
`
	case "lua":
		return `-- OmniPeek Lua 样本
local items = {"图片", "文档", "压缩包"}
for i, item in ipairs(items) do
  print(i .. " " .. item)
end
`
	case "html", "htm":
		return htmlBody()
	case "css":
		return `/* OmniPeek CSS 样本 */
.card {
  max-width: 900px;
  margin: 0 auto;
  padding: 24px 32px;
  border-radius: 14px;
  font-family: "Microsoft YaHei UI", sans-serif;
}
.card h1 { color: #0a6cff; }
`
	case "scss", "less", "sass", "styl":
		return `// OmniPeek 样式样本
$accent: #0a6cff;
$radius: 14px;

.card {
  color: $accent;
  border-radius: $radius;
  .title { font-weight: 600; }
}
`
	case "vue":
		return `<template>
  <div class="card">
    <h1>{{ title }}</h1>
    <ul><li v-for="item in items" :key="item">{{ item }}</li></ul>
  </div>
</template>

<script setup>
const title = "OmniPeek";
const items = ["图片", "文档", "压缩包"];
</script>

<style scoped>
.card { padding: 24px; font-family: "Microsoft YaHei", sans-serif; }
</style>
`
	case "svelte":
		return `<script>
  let items = ["图片", "文档", "压缩包"];
</script>

<h1>OmniPeek</h1>
<ul>
  {#each items as item}
    <li>{item}</li>
  {/each}
</ul>

<style>
  h1 { color: #0a6cff; }
</style>
`
	case "tex":
		return `% OmniPeek LaTeX 样本
\documentclass{article}
\usepackage[UTF8]{ctex}
\begin{document}
\title{OmniPeek 测试文档}
\maketitle
\section{简介}
这是一个包含中文的 LaTeX 样本。
\end{document}
`
	case "adoc", "asciidoc", "asc", "ad":
		return `= OmniPeek AsciiDoc 样本
:lang: zh-CN

== 简介

这是一段中文正文，使用 *AsciiDoc* 语法。

* 第一项
* 第二项

|===
| 格式 | 预览器
| adoc | text
|===
`
	case "rst":
		return `OmniPeek reStructuredText 样本
================================

这是一段中文正文。

* 第一项
* 第二项

.. code-block:: go

   fmt.Println("你好")
`
	case "typ", "typst":
		return `#set text(lang: "zh", font: "Microsoft YaHei")

= OmniPeek Typst 样本

这是一段中文正文。

- 第一项
- 第二项
`
	case "dockerfile":
		return `# OmniPeek Dockerfile 样本
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY . .
RUN go build -o /out/omnip .

FROM alpine:3.20
COPY --from=build /out/omnip /usr/local/bin/omnip
ENTRYPOINT ["omnip"]
`
	case "cmake":
		return `# OmniPeek CMake 样本
cmake_minimum_required(VERSION 3.20)
project(omnip CXX)

set(CMAKE_CXX_STANDARD 20)
add_executable(omnip main.cpp)
target_compile_definitions(omnip PRIVATE VERSION="1.0.0")
`
	case "mk", "make", "ninja":
		return `# OmniPeek 构建样本
.PHONY: all test clean

all: build

build:
	go build -o bin/omnip ./cmd/omnip

test:
	go test ./...

clean:
	rm -rf bin
`
	case "xshd":
		return `<?xml version="1.0"?>
<SyntaxDefinition name="OmniPeek" xmlns="http://icsharpcode.net/sharpdevelop/syntaxdefinition/2008">
  <Color name="Comment" foreground="#008000"/>
  <RuleSet>
    <Span color="Comment" begin="//" />
  </RuleSet>
</SyntaxDefinition>
`
	case "aspx", "asp", "jsp", "ftl":
		return `<%-- OmniPeek 模板样本 --%>
<html>
<head><title>OmniPeek</title></head>
<body>
<h1>你好，OmniPeek</h1>
<% for (int i = 0; i < 3; i++) { %>
  <p>第 <%= i + 1 %> 项</p>
<% } %>
</body>
</html>
`
	}

	// 精确文件名样本。
	switch strings.ToLower(name) {
	case "makefile":
		return textOf("make", name)
	case "dockerfile":
		return textOf("dockerfile", name)
	case "go.mod":
		return `module OmniPeek/sample

go 1.22

require (
	golang.org/x/text v0.21.0
)
`
	case "go.sum":
		return "golang.org/x/text v0.21.0 h1:OmniPeekTestHashAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n"
	case "cargo.toml":
		return textOf("toml", name)
	case "requirements.txt":
		return `# OmniPeek Python 依赖样本
requests==2.32.0
pyyaml==6.0.1
`
	case "gemfile":
		return `# OmniPeek Gemfile 样本
source "https://rubygems.org"
gem "rake", "~> 13.0"
`
	case "license", "readme", "changelog", "authors":
		return "OmniPeek " + strings.ToUpper(name) + " 样本\n\n这是精确文件名测试，内容为纯文本。\n"
	}

	if snippet, ok := codeSnippets[ext]; ok {
		return snippet
	}
	return fmt.Sprintf("// OmniPeek 全格式测试样本\n// 扩展名：.%s\n\n/* 这段内容用于验证文本预览与语法高亮。 */\nfunction sample() {\n\treturn \"你好，OmniPeek\";\n}\n", ext)
}

func htmlBody() string {
	return `<!doctype html>
<html lang="zh-CN">
<head><meta charset="utf-8"><title>OmniPeek HTML 样本</title></head>
<body>
<h1>你好，OmniPeek</h1>
<p>这是一个本地 HTML 样本。</p>
</body>
</html>
`
}

// codeSnippets 让常见语言有像样的示例，其余扩展名走通用模板。
var codeSnippets = map[string]string{
	"swift":         "// OmniPeek Swift 样本\nlet items = [\"图片\", \"文档\", \"压缩包\"]\nfor (i, item) in items.enumerated() {\n    print(\"\\(i) \\(item)\")\n}\n",
	"kt":            "// OmniPeek Kotlin 样本\nfun main() {\n    val items = listOf(\"图片\", \"文档\", \"压缩包\")\n    items.forEachIndexed { i, item -> println(\"$i $item\") }\n}\n",
	"kts":           "// OmniPeek Kotlin Script 样本\nval items = listOf(\"图片\", \"文档\")\nitems.forEach { println(it) }\n",
	"scala":         "// OmniPeek Scala 样本\nobject Hello extends App {\n  val items = List(\"图片\", \"文档\", \"压缩包\")\n  items.zipWithIndex.foreach { case (item, i) => println(s\"$i $item\") }\n}\n",
	"clj":           "; OmniPeek Clojure 样本\n(doseq [[i item] (map-indexed vector [\"图片\" \"文档\"])]\n  (println i item))\n",
	"ex":            "# OmniPeek Elixir 样本\nitems = [\"图片\", \"文档\", \"压缩包\"]\nEnum.with_index(items) |> Enum.each(fn {item, i} -> IO.puts(\"#{i} #{item}\") end)\n",
	"erl":           "%% OmniPeek Erlang 样本\n-module(omnip).\n-export([main/0]).\nmain() -> io:format(\"你好，OmniPeek~n\").\n",
	"hs":            "-- OmniPeek Haskell 样本\nmain :: IO ()\nmain = mapM_ putStrLn [\"图片\", \"文档\", \"压缩包\"]\n",
	"zig":           "// OmniPeek Zig 样本\nconst std = @import(\"std\");\npub fn main() void {\n    std.debug.print(\"你好，OmniPeek\\n\", .{});\n}\n",
	"dart":          "// OmniPeek Dart 样本\nvoid main() {\n  for (var item in [\"图片\", \"文档\", \"压缩包\"]) {\n    print(item);\n  }\n}\n",
	"r":             "# OmniPeek R 样本\nitems <- c(\"图片\", \"文档\", \"压缩包\")\nfor (item in items) print(item)\n",
	"groovy":        "// OmniPeek Groovy 样本\ndef items = [\"图片\", \"文档\"]\nitems.eachWithIndex { item, i -> println(\"$i $item\") }\n",
	"sol":           "// SPDX-License-Identifier: MIT\npragma solidity ^0.8.0;\ncontract OmniPeek {\n    string public name = \"OmniPeek\";\n}\n",
	"pl":            "#!/usr/bin/perl\nuse strict;\nuse warnings;\nmy @items = (\"图片\", \"文档\");\nprint \"$_\\n\" for @items;\n",
	"pm":            "package OmniPeek;\nuse strict;\nsub greet { return \"你好，OmniPeek\"; }\n1;\n",
	"tcl":           "# OmniPeek Tcl 样本\nforeach item {图片 文档 压缩包} {\n    puts $item\n}\n",
	"pas":           "{ OmniPeek Pascal 样本 }\nprogram Hello;\nbegin\n  writeln('你好，OmniPeek');\nend.\n",
	"f90":           "! OmniPeek Fortran 样本\nprogram hello\n  print *, '你好，OmniPeek'\nend program hello\n",
	"cob":           "      * OmniPeek COBOL 样本\n       IDENTIFICATION DIVISION.\n       PROGRAM-ID. HELLO.\n       PROCEDURE DIVISION.\n           DISPLAY '你好，OmniPeek'.\n           STOP RUN.\n",
	"vhd":           "-- OmniPeek VHDL 样本\nentity hello is end entity;\narchitecture rtl of hello is\nbegin\nend architecture;\n",
	"v":             "// OmniPeek Verilog 样本\nmodule hello;\n  initial $display(\"你好，OmniPeek\");\nendmodule\n",
	"qml":           "// OmniPeek QML 样本\nimport QtQuick 2.15\nRectangle {\n    width: 200; height: 100\n    Text { text: \"你好，OmniPeek\" }\n}\n",
	"lean":          "-- OmniPeek Lean 样本\ndef hello : String := \"你好，OmniPeek\"\n#eval IO.println hello\n",
	"agda":          "-- OmniPeek Agda 样本\nmodule hello where\n\npostulate greeting : String\n",
	"idr":           "-- OmniPeek Idris 样本\nmodule Main\n\nmain : IO ()\nmain = putStrLn \"你好，OmniPeek\"\n",
	"coq":           "(* OmniPeek Coq 样本 *)\nTheorem hello : True.\nProof. exact I. Qed.\n",
	"sml":           "(* OmniPeek SML 样本 *)\nval greeting = \"你好，OmniPeek\"\n",
	"racket":        "#lang racket\n(displayln \"你好，OmniPeek\")\n",
	"rkt":           "#lang racket\n(displayln \"你好，OmniPeek\")\n",
	"scm":           ";; OmniPeek Scheme 样本\n(display \"你好，OmniPeek\")\n(newline)\n",
	"lisp":          "; OmniPeek Lisp 样本\n(format t \"你好，OmniPeek~%\")\n",
	"el":            ";; OmniPeek Emacs Lisp 样本\n(message \"你好，OmniPeek\")\n",
	"fs":            "// OmniPeek F# 样本\n[<EntryPoint>]\nlet main _ =\n    printfn \"你好，OmniPeek\"\n    0\n",
	"jl":            "# OmniPeek Julia 样本\nfor item in [\"图片\", \"文档\"]\n    println(item)\nend\n",
	"nim":           "# OmniPeek Nim 样本\necho \"你好，OmniPeek\"\n",
	"m":             "// OmniPeek Objective-C 样本\n#import <Foundation/Foundation.h>\nint main() { NSLog(@\"你好，OmniPeek\"); return 0; }\n",
	"mm":            "// OmniPeek Objective-C++ 样本\n#import <Foundation/Foundation.h>\nint main() { NSLog(@\"你好，OmniPeek\"); return 0; }\n",
	"asm":           "; OmniPeek 汇编样本\nsection .text\nglobal _start\n_start:\n    mov eax, 1\n    ret\n",
	"s":             "; OmniPeek 汇编样本\n.text\n.globl main\nmain:\n    ret\n",
	"bas":           "' OmniPeek BASIC 样本\nPRINT \"你好，OmniPeek\"\n",
	"ahk":           "; OmniPeek AutoHotkey 样本\nMsgBox, 你好，OmniPeek\n",
	"coffee":        "# OmniPeek CoffeeScript 样本\nitems = [\"图片\", \"文档\"]\nitems.forEach (item) -> console.log item\n",
	"hlsl":          "// OmniPeek HLSL 样本\nfloat4 main(float4 pos : SV_POSITION) : SV_Target { return float4(1, 1, 1, 1); }\n",
	"glsl":          "// OmniPeek GLSL 样本\n#version 330 core\nout vec4 FragColor;\nvoid main() { FragColor = vec4(1.0); }\n",
	"wgsl":          "// OmniPeek WGSL 样本\n@fragment\nfn main() -> @location(0) vec4<f32> { return vec4<f32>(1.0); }\n",
	"metal":         "// OmniPeek Metal 样本\n#include <metal_stdlib>\nusing namespace metal;\n",
	"for":           "! OmniPeek Fortran 样本\nprogram hello\n  print *, '你好，OmniPeek'\nend program hello\n",
	"f":             "! OmniPeek Fortran 样本\n      PROGRAM HELLO\n      PRINT *, '你好，OmniPeek'\n      END\n",
	"f95":           "! OmniPeek Fortran 样本\nprogram hello\n  print *, '你好，OmniPeek'\nend program hello\n",
	"f03":           "! OmniPeek Fortran 样本\nprogram hello\n  print *, '你好，OmniPeek'\nend program hello\n",
	"f08":           "! OmniPeek Fortran 样本\nprogram hello\n  print *, '你好，OmniPeek'\nend program hello\n",
	"adb":           "-- OmniPeek Ada 样本\nwith Ada.Text_IO; use Ada.Text_IO;\nprocedure Hello is\nbegin\n   Put_Line (\"你好，OmniPeek\");\nend Hello;\n",
	"ads":           "-- OmniPeek Ada 规格样本\npackage OmniPeek is\n   procedure Greet;\nend OmniPeek;\n",
	"cbl":           "      * OmniPeek COBOL 样本\n       IDENTIFICATION DIVISION.\n       PROGRAM-ID. HELLO.\n       PROCEDURE DIVISION.\n           DISPLAY '你好，OmniPeek'.\n           STOP RUN.\n",
	"tmac":          ".\\\" OmniPeek troff 样本\n.TH OMNIPEEK 1\n.SH NAME\nomnip \\- 预览器测试\n",
	"roff":          ".\\\" OmniPeek roff 样本\n.TH OMNIPEEK 1\n.SH 名称\nomnip \\- 预览器测试\n",
	"man":           ".\\\" OmniPeek man 样本\n.TH OMNIPEEK 1\n.SH NAME\nomnip \\- preview test\n",
	"ms":            ".\\\" OmniPeek ms 样本\n.TL\nOmniPeek\n.AU\ngentestset\n.PP\n中文正文。\n",
	"me":            ".\\\" OmniPeek me 样本\n.TL\nOmniPeek\n.PP\n中文正文。\n",
	"troff":         ".\\\" OmniPeek troff 样本\n.TH OMNIPEEK 1\n.SH NAME\nomnip\n",
	"pf":            "# OmniPeek pf 样本\npass in proto tcp from any to any port 8080\nblock in proto tcp from any to any port 23\n",
	"gitignore":     "# OmniPeek .gitignore 样本\napp/bin/\nnode_modules/\n*.log\n",
	"editorconfig":  "root = true\n\n[*]\ncharset = utf-8\nindent_style = tab\n",
	"dockerignore":  "node_modules\napp/bin\n*.log\n",
	"npmrc":         "registry=https://registry.npmjs.org/\n",
	"prettierrc":    "{\n  \"semi\": true,\n  \"singleQuote\": false\n}\n",
	"eslintrc":      "{\n  \"env\": {\"browser\": true},\n  \"extends\": \"eslint:recommended\"\n}\n",
	"babelrc":       "{\n  \"presets\": [\"@babel/preset-env\"]\n}\n",
	"yarnrc":        "registry \"https://registry.yarnpkg.com\"\n",
	"htaccess":      "RewriteEngine On\nRewriteRule ^index\\.html$ - [L]\n",
	"gitattributes": "* text=auto eol=lf\n",
	"gitmodules":    "[submodule \"demo\"]\n\tpath = demo\n\turl = https://example.com/demo.git\n",
	"lock":          "# OmniPeek lockfile 样本\nversion = 1\n",
	"service":       "[Unit]\nDescription=OmniPeek daemon\n\n[Service]\nExecStart=/usr/local/bin/omnip\n",
	"desktop":       "[Desktop Entry]\nType=Application\nName=OmniPeek\nComment=文件预览器\nExec=omnip %f\n",
	"gitkeep":       "",
	"hosts":         "127.0.0.1 localhost\n",
}
