**stegit** is a simple command-line tool to encode data into a JPEG or PNG image. It's my attempt to create a CLI tool that can encode and also encrypt the data with AES256 encryption. 

## You can install it by running the following command:

```bash
git clone github.com/aliraza944/stegit

cd stegit

go build

go install

```
## Usage

### Encoding 
```bash
stegit -c <your-carrier-image-path> -d <data-you-want-to-encode>
```

### Encoding with Encryption
```bash
stegit -c <your-carrier-image-path> -d <data-you-want-to-encode> -k <32-letter-encryption-key>
```
### Decoding
```bash
stegit -c <path-to-file-in-which-your-data-is-encoded> -m d
```
### Decoding and Decryption
```bash
stegit -c <path-to-file-in-which-your-data-is-encoded> -m d -k <32-letter-encryption-key>
```
