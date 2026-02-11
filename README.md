# Gnome
Gnome is a CLI tool to encrypt and decrypt images. This is built using [Golang](https://go.dev/) with [Cobra](https://github.com/spf13/cobra).

## Purpose
I simply needed two things: 
1. A way to 'hide' and 'reveal' images I had but at the same time, make it only viewable to me.
2. An excuse to make something using Golang.

## Usage

Before using, you will need to indicate the `--path` and `--password` for the following commands:

The `--path` is needed to find the images that you will use the commands on, and the `--password` is used for encryption purposes (AES-GCM (Galois/Counter Mode)) .

To `encrypt` , use the command `gnome hide`

Example:
> gnome hide --path "D:/Path/To/My/Folder" --password "SecretPassword"

Example:

To `decrypt` , use the command `gnome reveal`
> gnome reveal --path "D:/Path/To/My/Folder" --password "SecretPassword"
