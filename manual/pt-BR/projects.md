# Projetos

Um projeto é uma pasta no seu computador com um chat só dela. A tela principal mostra todos eles e o que está acontecendo em cada um.

![A tela principal: limites, tarefas e projetos](img/home.webp)

## Onde ficam os projetos

Tudo o que está na pasta `~/Dev` do seu computador é um projeto. Coloque uma pasta ali e ela aparece no app. Comece um projeto no app e a pasta dele aparece ali, já com o git configurado.

A pasta está em outro lugar e precisa continuar lá? Execute dentro dela, no computador:

```sh
~/.local/bin/hegemon add
```

## Encontre-se na lista

- Os projetos usados nas últimas duas semanas ficam no topo. O resto está em **Outros projetos**.
- Deslize um projeto para a direita para **Fixar**: ele fica sempre no topo.
- Deslize para a esquerda para **Arquivar** ou para abrir **Mais**: ali você muda o nome, vê os arquivos ou exclui o projeto.
- **Buscar** encontra um projeto pelo nome, pela descrição ou pela última mensagem. Para procurar em um chat inteiro, use **Buscar** no menu daquele chat.

Se você tem um só projeto, o app abre direto no chat dele, e a lista fica um passo atrás.

## Arquivar ou excluir

| | O chat | A pasta no computador |
| --- | --- | --- |
| **Arquivar** | Sai da lista e volta com **Desarquivar** | Fica |
| **Excluir** | Vai para **Chats excluídos**, nos ajustes | Vai para o Lixo |

Uma pasta conectada com `hegemon add` nunca é jogada fora: o projeto sai do app, e a pasta fica onde estava.
