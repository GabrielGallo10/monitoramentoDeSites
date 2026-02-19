package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	versao              = 1.1
	arquivoURLs         = "config/urls.txt"
	arquivoLog          = "log.txt"
	quantidadeCiclos    = 5
	intervaloEntreCiclos = 5 * time.Second
)

func main() {
	exibirIntroducao()
	for {
		opcao := exibirMenu()
		switch opcao {
		case 1:
			iniciarMonitoramento()
		case 2:
			exibirLogs()
		case 0:
			fmt.Println("Saindo do programa...")
			os.Exit(0)
		default:
			fmt.Println("Opção inválida!")
		}
	}
}

func exibirIntroducao() {
	fmt.Println("Olá! Monitorador de Sites")
	fmt.Printf("Versão: %s\n", strconv.FormatFloat(versao, 'f', 1, 64))
}

func exibirMenu() int {
	fmt.Println("--------------------------------")
	fmt.Println("1 - Iniciar monitoramento")
	fmt.Println("2 - Exibir logs")
	fmt.Println("0 - Sair do programa")
	fmt.Println("--------------------------------")
	var opcao int
	fmt.Scan(&opcao)
	return opcao
}

func iniciarMonitoramento() {
	fmt.Println("Iniciando monitoramento...")
	urls := carregarURLs()
	if len(urls) == 0 {
		fmt.Println("Nenhuma URL em config/urls.txt. Adicione URLs (uma por linha).")
		return
	}
	for i := 0; i < quantidadeCiclos; i++ {
		for _, url := range urls {
			testarURL(url)
		}
		if i < quantidadeCiclos-1 {
			time.Sleep(intervaloEntreCiclos)
		}
		fmt.Println("--------------------------------")
	}
}

func testarURL(url string) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Erro ao acessar %s: %v\n", url, err)
		registrarLog(url, false)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		fmt.Printf("OK | %s\n", url)
		registrarLog(url, true)
	} else {
		fmt.Printf("Falha | %s (status: %d)\n", url, resp.StatusCode)
		registrarLog(url, false)
	}
}

func carregarURLs() []string {
	f, err := os.Open(arquivoURLs)
	if err != nil {
		fmt.Println("Erro ao abrir arquivo de URLs:", err)
		return nil
	}
	defer f.Close()

	var urls []string
	reader := bufio.NewReader(f)
	for {
		linha, err := reader.ReadString('\n')
		linha = strings.TrimSpace(linha)
		if linha != "" {
			urls = append(urls, linha)
		}
		if err == io.EOF {
			break
		}
	}
	return urls
}

func registrarLog(url string, online bool) {
	f, err := os.OpenFile(arquivoLog, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Println("Erro ao abrir log:", err)
		return
	}
	defer f.Close()
	linha := fmt.Sprintf("%s | %s | online: %s\n",
		time.Now().Format("02/01/2006 15:04:05"), url, strconv.FormatBool(online))
	f.WriteString(linha)
}

func exibirLogs() {
	fmt.Println("Exibindo logs...")
	f, err := os.Open(arquivoLog)
	if err != nil {
		fmt.Println("Nenhum log encontrado ou erro ao abrir:", err)
		return
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	for {
		linha, err := reader.ReadString('\n')
		fmt.Print(strings.TrimSpace(linha))
		if err == io.EOF {
			break
		}
		fmt.Println()
	}
}
