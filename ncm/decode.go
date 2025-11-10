// Package ncm provides functionality to decode NetEase Cloud Music (NCM) encrypted files.
//
// NCM is a proprietary encrypted audio format used by NetEase Cloud Music.
// This package implements the complete decryption process to convert NCM files
// to standard audio formats (MP3, FLAC, etc.).
package ncm

import (
	"bytes"
	"crypto/aes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Hardcoded AES keys used for decrypting NCM file components
var (
	coreKey = []byte{0x68, 0x7A, 0x48, 0x52, 0x41, 0x6D, 0x73, 0x6F, 0x35, 0x6B, 0x49, 0x6E, 0x62, 0x61, 0x78, 0x57} // Core key for decrypting audio key
	metaKey = []byte{0x23, 0x31, 0x34, 0x6C, 0x6A, 0x6B, 0x5F, 0x21, 0x5C, 0x5D, 0x26, 0x30, 0x55, 0x3C, 0x27, 0x28} // Meta key for decrypting metadata
)

// Metadata represents the metadata embedded in an NCM file
type Metadata struct {
	MusicName string     `json:"musicName"` // Song title
	Artist    [][]string `json:"artist"`    // Artist(s) - nested array format
	Format    string     `json:"format"`    // Audio format (mp3, flac, etc.)
	Album     string     `json:"album"`     // Album name
}

// Decode decrypts an NCM file and writes the decrypted audio to a new file.
// The output file is created in the same directory as the input file,
// with the filename format: "Artist - SongName.format"
//
// Returns an error if decryption fails at any step.
func Decode(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Read header
	header := make([]byte, 8)
	if _, err := file.Read(header); err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}
	if !bytes.Equal(header, []byte{0x43, 0x54, 0x45, 0x4E, 0x46, 0x44, 0x41, 0x4D}) {
		return errors.New("not a valid ncm file")
	}

	// Skip 2 bytes
	if _, err := file.Seek(2, 1); err != nil {
		return fmt.Errorf("failed to seek file: %w", err)
	}

	// Core key
	coreKeyLenBytes := make([]byte, 4)
	if _, err := file.Read(coreKeyLenBytes); err != nil {
		return fmt.Errorf("failed to read core key length: %w", err)
	}
	coreKeyLen := binary.LittleEndian.Uint32(coreKeyLenBytes)
	encryptedCoreKey := make([]byte, coreKeyLen)
	if _, err := file.Read(encryptedCoreKey); err != nil {
		return fmt.Errorf("failed to read encrypted core key: %w", err)
	}

	for i := range encryptedCoreKey {
		encryptedCoreKey[i] ^= 0x64
	}

	coreBlock, err := aes.NewCipher(coreKey)
	if err != nil {
		return fmt.Errorf("failed to create core cipher: %w", err)
	}
	decryptedCoreKey := make([]byte, len(encryptedCoreKey))
	for i := 0; i < len(encryptedCoreKey); i += 16 {
		coreBlock.Decrypt(decryptedCoreKey[i:i+16], encryptedCoreKey[i:i+16])
	}

	// Remove PKCS7 padding
	if len(decryptedCoreKey) > 0 {
		padLen := int(decryptedCoreKey[len(decryptedCoreKey)-1])
		if padLen > 0 && padLen <= 16 && padLen <= len(decryptedCoreKey) {
			decryptedCoreKey = decryptedCoreKey[:len(decryptedCoreKey)-padLen]
		}
	}

	decryptedCoreKey = decryptedCoreKey[17:] // remove "neteasecloudmusic"

	// Meta data
	metaLenBytes := make([]byte, 4)
	if _, err := file.Read(metaLenBytes); err != nil {
		return fmt.Errorf("failed to read meta length: %w", err)
	}
	metaLen := binary.LittleEndian.Uint32(metaLenBytes)
	encryptedMeta := make([]byte, metaLen)
	if _, err := file.Read(encryptedMeta); err != nil {
		return fmt.Errorf("failed to read encrypted meta: %w", err)
	}

	for i := range encryptedMeta {
		encryptedMeta[i] ^= 0x63
	}

	encodedMeta, err := base64.StdEncoding.DecodeString(string(encryptedMeta[22:]))
	if err != nil {
		return fmt.Errorf("failed to decode base64 meta: %w", err)
	}

	metaBlock, err := aes.NewCipher(metaKey)
	if err != nil {
		return fmt.Errorf("failed to create meta cipher: %w", err)
	}
	decryptedMeta := make([]byte, len(encodedMeta))
	for i := 0; i < len(encodedMeta); i += 16 {
		metaBlock.Decrypt(decryptedMeta[i:i+16], encodedMeta[i:i+16])
	}

	// Unpad
	padLen := int(decryptedMeta[len(decryptedMeta)-1])
	decryptedMeta = decryptedMeta[:len(decryptedMeta)-padLen]

	var meta Metadata
	if err := json.Unmarshal(decryptedMeta[6:], &meta); err != nil { // remove "music:"
		return fmt.Errorf("failed to unmarshal meta json: %w", err)
	}

	//CRC32 check, skip
	if _, err := file.Seek(9, 1); err != nil {
		return fmt.Errorf("failed to seek file: %w", err)
	}

	// Image
	imageLenBytes := make([]byte, 4)
	if _, err := file.Read(imageLenBytes); err != nil {
		return fmt.Errorf("failed to read image length: %w", err)
	}
	imageLen := binary.LittleEndian.Uint32(imageLenBytes)
	imageData := make([]byte, imageLen)
	if _, err := file.Read(imageData); err != nil {
		return fmt.Errorf("failed to read image data: %w", err)
	}

	// Step 5: Audio data decryption - Initialize cipher with decrypted core key
	cipher := newNCMCipher(decryptedCoreKey)

	outputFileName := fmt.Sprintf("%s - %s.%s", meta.Artist[0][0], meta.MusicName, meta.Format)
	outputFilePath := filepath.Join(filepath.Dir(filePath), outputFileName)
	outputFile, err := os.Create(outputFilePath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	// Step 6: Decrypt and write audio data in chunks
	buffer := make([]byte, 4096)
	offset := 0 // Track total bytes processed (for logging/debugging)
	for {
		n, err := file.Read(buffer)
		if n == 0 {
			break
		}
		if err != nil && err.Error() != "EOF" {
			return fmt.Errorf("failed to read audio data: %w", err)
		}

		// Decrypt the buffer with offset
		cipher.decryptWithOffset(buffer[:n], offset)
		offset += n

		if _, err := outputFile.Write(buffer[:n]); err != nil {
			return fmt.Errorf("failed to write decrypted audio data: %w", err)
		}
	}

	return nil
}

// ncmCipher represents the NCM audio cipher using a static lookup table.
// Unlike standard RC4, this cipher uses a modified KSA and a static keyBox
// that is not modified during decryption.
type ncmCipher struct {
	keyBox [256]byte // Static lookup table for decryption
}

// newNCMCipher creates a new NCM cipher with the given key.
// It initializes the keyBox using a modified RC4 Key Scheduling Algorithm (KSA).
//
// The KSA differs from standard RC4 in that it:
//   - Uses a different accumulation pattern (swap + lastByte + key)
//   - Tracks the lastByte across iterations
//   - Explicitly manages key offset wrapping
//
// Reference: Based on ncmppGui implementation
func newNCMCipher(key []byte) *ncmCipher {
	c := &ncmCipher{}
	keyLen := len(key)

	// Initialize key box with 0-255
	for i := 0; i < 256; i++ {
		c.keyBox[i] = byte(i)
	}

	// KSA - Key Scheduling Algorithm (modified RC4)
	var swap byte
	var c_var byte = 0
	var lastByte byte = 0
	var keyOffset int = 0

	for i := 0; i < 256; i++ {
		swap = c.keyBox[i]
		c_var = (swap + lastByte + key[keyOffset]) & 0xff
		keyOffset++
		if keyOffset >= keyLen {
			keyOffset = 0
		}
		c.keyBox[i] = c.keyBox[c_var]
		c.keyBox[c_var] = swap
		lastByte = c_var
	}

	return c
}

// decryptWithOffset decrypts the data in place using NCM's static lookup table algorithm.
//
// CRITICAL Implementation Details:
//   - Loop starts at i=1 (not 0) - this is essential!
//   - Uses j = i & 0xff to get the lower 8 bits
//   - KeyBox is NOT modified during decryption (static lookup)
//   - Formula: keyBox[(keyBox[j] + keyBox[(keyBox[j] + j) & 0xff]) & 0xff]
//   - offset parameter is kept for potential future use but not used in current implementation
//
// This algorithm is unique to NCM format and differs significantly from standard RC4 PRGA.
// Reference: ncmppGui/src/ncmdump.cpp lines 272-276
func (c *ncmCipher) decryptWithOffset(data []byte, offset int) {
	for i := 1; i <= len(data); i++ {
		j := i & 0xff
		data[i-1] ^= c.keyBox[(c.keyBox[j]+c.keyBox[(c.keyBox[j]+byte(j))&0xff])&0xff]
	}
}
