package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"unicode/utf8"

	"github.com/creack/pty"
	"golang.org/x/term"
)

func main() {
	// Abre o arquivo de comandos
	logFile, err := os.Create("comandos.txt")
	if err != nil {
		panic(err)
	}
	defer logFile.Close()

	logFile.Sync()

	// Prepara o shell
	cmd := exec.Command("/bin/zsh")
	ptmx, err := pty.Start(cmd)
	if err != nil {
		panic(err)
	}
	defer ptmx.Close()

	// Modo raw
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	// Repassa saída do shell para a tela (não salva nada)
	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := ptmx.Read(buf)
			if err != nil {
				return
			}
			os.Stdout.Write(buf[:n])
		}
	}()

	reader := bufio.NewReader(os.Stdin)
	var cmdBuf string

	for {
		b, err := reader.ReadByte()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Erro lendo stdin:", err)
			return
		}

		// Sempre envia para o shell
		_, _ = ptmx.Write([]byte{b})

		switch b {

		// ENTER: salva o comando final em UMA linha
		case 13, 10: // '\r' ou '\n'
			if len(cmdBuf) > 0 {
				trimmed := cmdBuf
				logFile.WriteString(trimmed + "\n")
				logFile.Sync()
			}
			cmdBuf = ""

		// Backspace
		case 127, 8:
			if len(cmdBuf) > 0 {
				_, size := utf8.DecodeLastRuneInString(cmdBuf)
				if size > 0 {
					cmdBuf = cmdBuf[:len(cmdBuf)-size]
				} else {
					cmdBuf = cmdBuf[:len(cmdBuf)-1]
				}
			}

		// Ctrl+D encerra
		case 4:
			return

		default:
			// Salva somente caracteres imprimíveis (evita setas etc.)
			if b >= 32 && b != 127 {
				cmdBuf += string(b)
			}
		}
	}
}
