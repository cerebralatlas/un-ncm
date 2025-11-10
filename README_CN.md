# un-ncm

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev/)

中文文档 | [English](README.md)

一个用 Go 语言编写的网易云音乐 NCM 格式解密工具。

## 功能特点

- 🎵 支持解密 NCM 格式文件为 MP3/FLAC
- ⚡ 快速、轻量级
- 🔒 支持完整的 NCM 加密格式
- 📦 单文件可执行程序，无需依赖

## 安装

### 方式一：下载 Release (推荐)

🚀 **v1.0.0** [从 GitHub Releases 下载](https://github.com/cerebralatlas/un-ncm/releases/latest)

- Windows 版本：`un-ncm-v1.0.0-windows-amd64.zip`
- 解压后运行 `un-ncm.exe`

### 方式二：使用 Go 安装

```bash
go install github.com/cerebralatlas/un-ncm@latest
```

### 方式三：从源码编译

```bash
# 克隆仓库
git clone https://github.com/cerebralatlas/un-ncm.git
cd un-ncm

# 编译
go build .

# (可选) 安装到 GOPATH
go install
```

## 使用方法

### 基本用法

```bash
# 解密单个文件
./un-ncm file.ncm

# 解密多个文件
./un-ncm file1.ncm file2.ncm file3.ncm

# Windows 系统
un-ncm.exe file.ncm
```

### 示例

```bash
# 解密示例文件
./un-ncm "xxx.ncm"

# 输出: xxx.mp3
```

> **注意**：解密后的文件保留原始音频的所有元数据信息。

## 技术细节

### NCM 文件格式

NCM（NetEase Cloud Music）是网易云音乐使用的加密音频格式。本工具实现了完整的解密流程：

1. **文件头验证** - 验证 `CTENFDAM` 标识
2. **密钥解密** - 使用 AES-ECB 解密核心密钥
3. **元数据解密** - 解密并解析音乐元数据（JSON）
4. **音频解密** - 使用修改版 RC4 算法解密音频数据

### 解密算法

音频数据使用了网易云音乐特有的加密算法（基于 RC4 的变种）：

- 使用静态查找表（keyBox）
- 不同于标准 RC4 的 PRGA 过程
- 循环从 `i=1` 开始（而非 0）

#### 关键实现要点

**1. PKCS7 Padding 处理**

解密核心密钥后必须移除 PKCS7 填充，否则会导致后续密钥盒初始化错误：

```go
// 移除 PKCS7 padding
if len(decryptedCoreKey) > 0 {
    padLen := int(decryptedCoreKey[len(decryptedCoreKey)-1])
    if padLen > 0 && padLen <= 16 {
        decryptedCoreKey = decryptedCoreKey[:len(decryptedCoreKey)-padLen]
    }
}
```

**2. 修改版 KSA 算法**

NCM 使用的密钥调度算法与标准 RC4 不同：

```go
// 使用 lastByte 追踪状态，显式管理 keyOffset
for i := 0; i < 256; i++ {
    swap = keyBox[i]
    c = (swap + lastByte + key[keyOffset]) & 0xff
    keyOffset = (keyOffset + 1) % keyLen
    keyBox[i], keyBox[c] = keyBox[c], keyBox[i]
    lastByte = c
}
```

**3. 静态查找表解密**

关键特点：循环从 `i=1` 开始，keyBox 保持不变

```go
for i := 1; i <= len(data); i++ {
    j := i & 0xff
    data[i-1] ^= keyBox[(keyBox[j] + keyBox[(keyBox[j]+byte(j)) & 0xff]) & 0xff]
}
```

## 项目结构

```
un-ncm/
├── main.go          # 程序入口
├── cmd/             # CLI 命令实现
│   └── root.go      # Cobra 命令定义
├── ncm/             # 核心解密逻辑
│   └── decode.go    # NCM 解密实现
└── README.md        # 本文件
```

## 开发

### 构建

```bash
go build .
```

### 测试

```bash
# 使用示例文件测试
./un-ncm "xxx.ncm"

# 验证输出文件头（应该是 ID3 标签）
# Windows PowerShell
Format-Hex "xxx.mp3" -Count 16

# Linux/Mac
xxd -l 16 "xxx.mp3"
```

预期输出应该以 `49 44 33` (ID3) 开头，表示解密成功。

### 依赖

```go
require (
    github.com/spf13/cobra v1.8.1
)
```

## 参考资料

本项目的解密算法实现参考了以下开源项目：

- [ncmppGui](https://github.com/Majjcom/ncmppGui) - C++ 实现的 NCM 转换工具
- [ncmdump](https://github.com/taurusxin/ncmdump) - 另一个 C++ 实现

## 许可证

本项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件

## 免责声明

本工具仅用于学习和研究目的。请尊重版权，支持正版音乐。

## 贡献

欢迎提交 Issue 和 Pull Request！

## 更新日志

### v1.0.0

- ✅ 实现完整的 NCM 解密功能
- ✅ 支持 MP3 和 FLAC 格式
- ✅ 基于 ncmppGui 的正确实现
