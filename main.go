package main

import (
	"bufio"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"github.com/auyer/steganography"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
)

type Options struct {
	carrier       string
	data          string
	encryptionKey string
	mode          string
}

func (o *Options) validation() error {

	if o.carrier == "" {
		return errors.New("File path missing. Please specify the file location.")
	}

	if o.data == "" && o.mode != "d" {
		return errors.New("ecoding message is missing")
	}

	if o.mode != "d" && o.mode != "e" {
		return errors.New("Mode (-m) must be 'e' (encrypt) or 'd' (decrypt).")
	}

	if _, err := os.Stat(o.carrier); err != nil {
		return errors.New("File not found.")
	}

	return nil

}

func checkError(e error) {
	if e != nil {
		fmt.Println(e)
		os.Exit(1)
	}
}

func main() {

	var opt Options
	flag.StringVar(&opt.carrier, "c", "", "carrier file path in which data is encoded")
	flag.StringVar(&opt.carrier, "carrier", "", "carrier file path in which data is encoded")
	flag.StringVar(&opt.data, "d", "", "data which will be encoded in the message")
	flag.StringVar(&opt.data, "data", "", "data which will be encoded in the message")
	flag.StringVar(&opt.encryptionKey, "k", "", "encryption key to encrypt the data")
	flag.StringVar(&opt.encryptionKey, "key", "", "encryption key to encrypt the data")
	flag.StringVar(&opt.mode, "m", "e", "mode for encryption of decryption")

	flag.Parse()

	err := opt.validation()
	checkError(err)

	if opt.mode == "d" {

		decryptFile(opt)
		fmt.Println("Decryption successful – file unlocked.")
	} else {
		encryptFile(opt)
		fmt.Println("Encryption finished – file secured")
	}

}

func encryptFile(opt Options) {
	if opt.encryptionKey != "" {
		opt.data = encryptData(opt.data, opt.encryptionKey)
	}

	inFile, _ := os.Open(opt.carrier)
	reader := bufio.NewReader(inFile)

	fileExt := filepath.Ext(opt.carrier)
	img := decodeImage(opt.carrier, reader)

	w := new(bytes.Buffer)
	err := steganography.Encode(w, img, []byte(opt.data))
	checkError(err)
	outFile, _ := os.Create("out_file" + fileExt)
	w.WriteTo(outFile)
	outFile.Close()

}

func decryptFile(opt Options) {

	inFile, _ := os.Open(opt.carrier)
	defer inFile.Close()

	reader := bufio.NewReader(inFile)
	img := decodeImage(opt.carrier, reader)

	sizeOfMessage := steganography.GetMessageSizeFromImage(img)

	msg := steganography.Decode(sizeOfMessage, img)

	output := string(msg)
	if opt.mode == "d" && opt.encryptionKey != "" {
		output = decryptData(msg, opt.encryptionKey)
	}

	fmt.Println(output)

}

func encryptData(data, k string) string {

	key := []byte(k)
	content := []byte(data)

	gcm, nonce := generateGCM(key)

	cipherText := gcm.Seal(nonce, nonce, content, nil)
	return hex.EncodeToString(cipherText)
}

func generateGCM(key []byte) (cipher.AEAD, []byte) {

	block, err := aes.NewCipher(key)

	if err != nil {
		checkError(errors.New("invalid key"))
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		checkError(errors.New("invalid key"))
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		checkError(errors.New("invalid key"))
	}

	return gcm, nonce

}

func decodeImage(path string, reader io.Reader) image.Image {

	var img image.Image
	fileExt := filepath.Ext(path)

	if fileExt == ".png" {

		img, _ = png.Decode(reader)
	}
	if fileExt == ".jpg" || fileExt == ".jepg" {

		img, _ = jpeg.Decode(reader)
	}
	return img
}

func decryptData(data []byte, k string) string {

	gcm, _ := generateGCM([]byte(k))

	decodedCipher, err := hex.DecodeString(string(data))
	if err != nil {
		checkError(errors.New("error decrypting file"))
	}
	decData, err := gcm.Open(nil, decodedCipher[:gcm.NonceSize()], decodedCipher[gcm.NonceSize():], nil)
	if err != nil {
		checkError(errors.New("error decrypting file"))
	}

	return string(decData)

}
