# Monitorador de Sites

Aplicação em Go que verifica periodicamente se um conjunto de sites está acessível e registra o resultado em log.

## Estrutura do projeto

```
.
├── main.go           # Código principal (menu, monitoramento, logs)
├── go.mod            # Módulo Go
├── config/
│   └── urls.txt      # Lista de URLs a monitorar (uma por linha)
├── log.txt           # Log de monitoramento (gerado automaticamente)
├── docs/             # Documentação adicional
└── README.md
```

## Requisitos

- [Go](https://go.dev/dl/) 1.21 ou superior

## Como usar

1. **Configurar as URLs**  
   Edite `config/urls.txt` e coloque uma URL por linha, por exemplo:

   ```
   https://www.alura.com.br
   https://www.caelum.com.br
   https://youtube.com
   ```

2. **Executar o programa** (na raiz do projeto):

   ```bash
   go run .
   ```

3. **Menu**
   - **1** – Iniciar monitoramento: faz 5 ciclos de verificação (um a cada 5 segundos) em todas as URLs.
   - **2** – Exibir logs: mostra o conteúdo de `log.txt`.
   - **0** – Sair.

## Formato do log

Cada linha do `log.txt` segue o padrão:

```
DD/MM/AAAA HH:MM:SS | URL | online: true/false
```

## Build

Para gerar o executável:

```bash
go build -o monitorador-sites .
```

No Windows, o binário será `monitorador-sites.exe` (ou o nome que você passar em `-o`).

## Documentação adicional

- [Uso e fluxo do programa](docs/uso.md)
