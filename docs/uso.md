# Uso e fluxo do programa

## Fluxo geral

1. Ao iniciar, o programa exibe uma mensagem de boas-vindas e a versão.
2. Em loop, mostra o menu e aguarda uma opção (1, 2 ou 0).
3. Conforme a opção:
   - **1** – Lê as URLs de `config/urls.txt`, executa 5 ciclos de verificação (intervalo de 5 s entre ciclos) e grava cada resultado em `log.txt`.
   - **2** – Lê e imprime o conteúdo de `log.txt`.
   - **0** – Encerra o programa.

## Monitoramento (opção 1)

- As URLs são lidas de `config/urls.txt` (uma URL por linha; linhas em branco são ignoradas).
- Para cada URL é feita uma requisição HTTP GET.
- Se o status for 200, a URL é considerada **online**; caso contrário, **offline**.
- Cada verificação é registrada em `log.txt` com data/hora, URL e status (online: true/false).
- São realizados 5 ciclos, com pausa de 5 segundos entre um ciclo e o próximo.

## Logs (opção 2)

- O conteúdo de `log.txt` é lido e exibido no terminal.
- Se o arquivo não existir ou não puder ser aberto, uma mensagem de erro é exibida.

## Arquivos importantes

| Arquivo          | Descrição |
|------------------|-----------|
| `config/urls.txt` | Lista de URLs a monitorar. Deve existir e ter pelo menos uma URL válida por linha. |
| `log.txt`        | Criado/atualizado pelo programa. Não é necessário criar manualmente. |

## Constantes (no código)

- `quantidadeCiclos`: número de ciclos de monitoramento (padrão: 5).
- `intervaloEntreCiclos`: tempo entre cada ciclo (padrão: 5 segundos).
- `arquivoURLs`: caminho do arquivo de URLs (`config/urls.txt`).
- `arquivoLog`: caminho do arquivo de log (`log.txt`).

Alterando essas constantes em `main.go` você pode mudar o número de ciclos, o intervalo e os caminhos dos arquivos.
