# un-ncm

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev/)

[中文文档](README_CN.md) | English

A command-line tool written in Go to decrypt NetEase Cloud Music (NCM) encrypted audio files.

## Features

- 🎵 Decrypt NCM format files to MP3/FLAC
- ⚡ Fast and lightweight
- 🔒 Support complete NCM encryption format
- 📦 Single executable file, no dependencies required

## Installation

### Option 1: Download Release (Recommended)

🚀 **v1.0.0** [Download from GitHub Releases](https://github.com/cerebralatlas/un-ncm/releases/latest)

- Windows: `un-ncm-v1.0.0-windows-amd64.zip`
- Extract and run `un-ncm.exe`

### Option 2: Install via Go

```bash
go install github.com/cerebralatlas/un-ncm@latest
```

### Option 3: Build from Source

```bash
# Clone the repository
git clone https://github.com/cerebralatlas/un-ncm.git
cd un-ncm

# Build
go build .

# (Optional) Install to GOPATH
go install
```

## Usage

### Basic Usage

```bash
# Decrypt a single file
./un-ncm file.ncm

# Decrypt multiple files
./un-ncm file1.ncm file2.ncm file3.ncm

# On Windows
un-ncm.exe file.ncm
```

### Example

```bash
# Decrypt example file
./un-ncm "song.ncm"

# Output: Artist - SongName.mp3
```

> **Note**: The decrypted file retains all original metadata from the source audio.

## Technical Details

### NCM File Format

NCM (NetEase Cloud Music) is an encrypted audio format used by NetEase Cloud Music. This tool implements the complete decryption process:

1. **Header Verification** - Verify `CTENFDAM` signature
2. **Key Decryption** - Decrypt core key using AES-ECB
3. **Metadata Decryption** - Decrypt and parse music metadata (JSON)
4. **Audio Decryption** - Decrypt audio data using modified RC4 algorithm

### Decryption Algorithm

The audio data uses NetEase Cloud Music's proprietary encryption algorithm (based on RC4 variant):

- Uses static lookup table (keyBox)
- Different from standard RC4 PRGA process
- Loop starts from `i=1` (not 0)

#### Key Implementation Details

**1. PKCS7 Padding Handling**

PKCS7 padding must be removed after decrypting the core key, otherwise the keyBox initialization will fail:

```go
// Remove PKCS7 padding
if len(decryptedCoreKey) > 0 {
    padLen := int(decryptedCoreKey[len(decryptedCoreKey)-1])
    if padLen > 0 && padLen <= 16 {
        decryptedCoreKey = decryptedCoreKey[:len(decryptedCoreKey)-padLen]
    }
}
```

**2. Modified KSA Algorithm**

NCM uses a different key scheduling algorithm than standard RC4:

```go
// Track state with lastByte, explicitly manage keyOffset
for i := 0; i < 256; i++ {
    swap = keyBox[i]
    c = (swap + lastByte + key[keyOffset]) & 0xff
    keyOffset = (keyOffset + 1) % keyLen
    keyBox[i], keyBox[c] = keyBox[c], keyBox[i]
    lastByte = c
}
```

**3. Static Lookup Table Decryption**

Key feature: Loop starts from `i=1`, keyBox remains unchanged

```go
for i := 1; i <= len(data); i++ {
    j := i & 0xff
    data[i-1] ^= keyBox[(keyBox[j] + keyBox[(keyBox[j]+byte(j)) & 0xff]) & 0xff]
}
```

## Project Structure

```
un-ncm/
├── main.go          # Entry point
├── cmd/             # CLI command implementation
│   └── root.go      # Cobra command definition
├── ncm/             # Core decryption logic
│   └── decode.go    # NCM decryption implementation
└── README.md        # This file
```

## Development

### Build

```bash
go build .
```

### Testing

```bash
# Test with example file
./un-ncm "song.ncm"

# Verify output file header (should be ID3 tag)
# Windows PowerShell
Format-Hex "song.mp3" -Count 16

# Linux/Mac
xxd -l 16 "song.mp3"
```

Expected output should start with `49 44 33` (ID3), indicating successful decryption.

### Dependencies

```go
require (
    github.com/spf13/cobra v1.8.1
)
```

## References

This project's decryption algorithm implementation references the following open-source projects:

- [ncmppGui](https://github.com/Majjcom/ncmppGui) - NCM converter implemented in C++
- [ncmdump](https://github.com/taurusxin/ncmdump) - Another C++ implementation

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Disclaimer

This tool is for educational and research purposes only. Please respect copyright and support genuine music.

## Contributing

Issues and Pull Requests are welcome!

## Changelog

### v1.0.0

- ✅ Complete NCM decryption functionality
- ✅ Support for MP3 and FLAC formats
- ✅ Based on correct implementation from ncmppGui
