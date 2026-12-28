# Sopro UI · Design para operação diária

Proposta visual para avaliação. Abra a página **00 · Pedidos | Desktop e mobile** no [FigCraft](sopro-ui-design-system.figcraft). As telas são estáticas e usam dados fictícios. A [galeria local](index.html) permite alternar tema e formato nas 86 prévias. Abra o HTML junto da pasta `previas`.

![Doze pedidos e detalhe do pedido selecionado](previas/desktop-Claro.png)

| Consulta | Conferência |
| --- | --- |
| ![Lista no celular](previas/lista-Claro.png) | ![Detalhe no celular](previas/detalhe-Claro.png) |

Também em modo escuro para [desktop](previas/desktop-Escuro.png), [consulta móvel](previas/lista-Escuro.png) e [conferência móvel](previas/detalhe-Escuro.png).

## Pasta de identidade visual

A marca Sopro UI tem agora uma pasta própria, **ManualMarcaSoproUI**, separada deste repositório e mantida pelo responsável do projeto. Antes de desenhar no FigCraft, use os materiais dela em vez de redesenhar ou recortar a logo de uma prancha.

| Pasta | Material | Uso no FigCraft |
| --- | --- | --- |
| `01-Logo` | Horizontal, vertical, símbolo e tipográfica, em seis versões de cor | Importar o SVG, que abre como vetor |
| `02-Icones` | Ícones de aplicativo, maskable e favicon | Telas de instalação e de início |
| `03-Divulgacao` | Imagem social, avatar e logos para README | Peças de divulgação |
| `04-Cores` | Paleta em CSS e JSON | Conferir com as variáveis do arquivo |
| `05-Manual` | Manual da marca, com 11 páginas | Área de proteção, tamanho mínimo e usos incorretos |
| `06-Fontes` | Inter e JetBrains Mono | Instalar antes de abrir as pranchas |

As logos desta pasta (`sopro-logo-light.png` e `sopro-logo-dark.png`), as do arquivo do FigCraft e as das prévias já vêm desse desenho. Para telas e componentes, esta especificação continua sendo a referência. O manual trata da marca.

## Coleção de interfaces

| Página | Conteúdo | Uso |
| --- | --- | --- |
| 00 | Pedidos | Consultar uma fila e aprovar um pedido |
| 01–04 | Fundamentos, componentes, seletores e feedback | Comparar variantes compactas e estados em duas pranchas por grupo, uma clara e outra escura |
| 05 | Clientes | Comparar o cadastro fiscal compacto com o formulário móvel |
| 06 | Árvore e acordeão | Navegar por categoria e editar seus dados |
| 07 | Data, data e hora, hora e agenda | Escolher um horário ou visualizar o mês e os eventos do dia |
| 08 | Kanban | Acompanhar quatro etapas no desktop e uma por vez no celular |
| 09 | Cards e carrossel | Comparar clientes sem avançar automaticamente |
| 10 | Cor | Escolher uma amostra, informar o HEX e conferir o efeito |
| 11 | Acesso | Entrar, corrigir credenciais e recuperar a senha |
| 12 | Estados do sistema | Distinguir uma interrupção temporária de um endereço inválido |
| 13 | DataView e DataGrid | Consultar lançamentos, agrupar por cidade e editar uma linha |
| 14 | Operações e formulários | Selecionar remessas em lote e cadastrar um pedido empresarial |
| 15 | [Tipografia](#tipografia) | Comparar os oito estilos e conferir números, campos e acentos |
| 16 | [Iconografia](#iconografia) | Consultar os 32 ícones do pacote e comparar aplicações |

### Como ler as pranchas

Os nomes no FigCraft e a galeria indicam a origem da funcionalidade. Todas as pranchas representam a identidade proposta.

- **Existente** indica um componente ou recurso demonstrado no tutor. Os dados e a apresentação podem variar.
- **Composição** reúne recursos disponíveis em um fluxo de aplicação. A disposição, a integração e as regras de negócio são exemplos.
- **Proposta** identifica uma extensão ou convenção visual em avaliação. O calendário mensal com eventos, o carrossel e o Kanban são exemplos.

### Operações e formulários

Em [Remessas](previas/remessas-desktop-Claro.png), a seleção parcial muda o estado do checkbox do cabeçalho e revela uma barra de ações. A seleção deve continuar visível ao alternar abas. No [celular](previas/remessas-mobile-Claro.png), as ações ocupam uma linha própria.

Em [Novo pedido](previas/faturamento-desktop-Claro.png), o país restringe a lista de cidades e a compra empresarial revela o campo fiscal. A adaptação brasileira usa CNPJ. A quantidade e o preço determinam o total. No [celular](previas/faturamento-mobile-Claro.png), a ordem de leitura acompanha o preenchimento.

### Referências verificadas no tutor local

Os links dependem do tutor na porta 8082. A galeria e as prévias podem ser abertas sem o servidor. O levantamento inclui recursos que ainda não têm prancha individual.

| Família | Exemplos | Comportamento a preservar |
| --- | --- | --- |
| Ações e exibição | [Botões](http://127.0.0.1:8082/ui/button), [exibição](http://127.0.0.1:8082/ui/display), [acordeão](http://127.0.0.1:8082/ui/accordion) | Distinguir carregamento, vazio e ação indisponível. Permitir uma ou várias seções abertas. |
| Entrada de dados | [Campos](http://127.0.0.1:8082/ui/inputs), [escolhas](http://127.0.0.1:8082/ui/choices), [moeda](http://127.0.0.1:8082/ui/numbers), [estrutura](http://127.0.0.1:8082/ui/form-structure) | Reservar espaço para máscaras, sufixos, valores localizados e grupos desativados. |
| Seleção especializada | [Cor](http://127.0.0.1:8082/ui/color), [arquivos](http://127.0.0.1:8082/ui/upload), [datas](http://127.0.0.1:8082/ui/dates) | Mostrar seleção contínua, restrições de arquivos e início e fim de períodos. |
| Navegação | [Menus](http://127.0.0.1:8082/ui/menus), [abas](http://127.0.0.1:8082/ui/tabs), [etapas](http://127.0.0.1:8082/ui/stepper), [comandos](http://127.0.0.1:8082/ui/palette) | Diferenciar foco e seleção, mostrar atalhos e preservar a posição da tarefa. |
| Dados | [Tabela](http://127.0.0.1:8082/ui/table), [grade](http://127.0.0.1:8082/ui/grid), [árvore](http://127.0.0.1:8082/ui/tree), [DataView](http://127.0.0.1:8082/ui/dataview) | Prever detalhes expansíveis, colunas fixas, redimensionamento, opções por coluna e menus de contexto. |
| Volume | [Listas virtuais](http://127.0.0.1:8082/ui/virtual), [consultas remotas](http://127.0.0.1:8082/ui/remote) | Distinguir paginação, rolagem virtual e carregamento incremental. |
| Camadas | [Feedback](http://127.0.0.1:8082/ui/feedback), [sobreposições](http://127.0.0.1:8082/ui/overlays), [janelas](http://127.0.0.1:8082/ui/windows) | Diferenciar confirmação bloqueante de janela flutuante e painel inferior. |
| Área de trabalho | [Admin](http://127.0.0.1:8082/ui/admin), [workspace](http://127.0.0.1:8082/ui/workspace) | Permitir navegação recolhida e abas com estado próprio e alterações pendentes. |
| Receitas | [Cadastro](http://127.0.0.1:8082/recipes/registry), [mestre e detalhe](http://127.0.0.1:8082/recipes/master-detail), [lote](http://127.0.0.1:8082/recipes/query), [dependências](http://127.0.0.1:8082/recipes/fields) | Preservar o contexto da lista, o escopo da seleção e a relação entre campos. |

### Grade financeira

A [consulta](previas/dataview-desktop-Claro.png) e os [grupos](previas/grupos-desktop-Claro.png) usam a [demonstração local de DataView](http://127.0.0.1:8082/ui/dataview) como referência. São exemplos independentes com dados do tutor traduzidos e formatados em reais.

- **Consulta** — Combinar busca global e filtros por coluna. Calcular a contagem e a soma de todos os registros filtrados antes de paginar. Alinhar valores à direita até o rodapé. Na ordenação múltipla, indicar sentido e prioridade ao lado de cada título ativo.
- **Grupos e edição** — A amostra de 25 registros combina agrupamento, filtros no cabeçalho e edição de linha. Separar o menu da coluna do filtro. Ao editar, preservar as demais linhas e distinguir as ações de salvar e cancelar.
- **Toque** — A [lista](previas/dataview-mobile-Claro.png) reserva espaço para o valor e o total. A [edição](previas/grupos-mobile-Claro.png) usa campos de 44 px e mantém a cidade visível. Essa composição móvel é uma proposta de interface.

### Regras compartilhadas

As pranchas de aplicação usam 1440 × 864 e 390 × 844 px. A navegação tem 210 px e o cabeçalho tem 60 px no desktop. No celular o cabeçalho tem 56 px. As margens de conteúdo são de 24 e 16 px, respectivamente. Os títulos de tela usam Inter semibold 24 px. Os controles têm cantos de 4 px e os painéis de 6 px. As divisórias usam 1 px. A grade de espaçamento parte de 4 px.

| Componente | Compacto | Desktop | Toque |
| --- | --- | --- | --- |
| Botão e campo de uma linha | 32 px | 36 px | 44 px |
| Raio dos controles | 4 px | 4 px | 4 px |
| Badge e chip | 24 px de altura, raio de 4 px | Igual | Igual |
| Cartão, painel e diálogo | Raio de 6 px | Igual | Igual |

A densidade compacta atende às ações dentro da grade, às ferramentas auxiliares e às listas de opções da biblioteca. O formulário de clientes usa controles de 36 px e a barra da grade usa 32 px. Os indicadores de estado são informativos. Quando acionáveis no celular, precisam de área de toque de 44 px. O foco usa contorno de 2 px. A marca de seleção de 3 px é independente da borda.

A página 01 do FigCraft mostra as medidas. A página 02 inclui os componentes mestres. Para comparar temas, sobreponha pranchas da mesma tela e largura pela origem. Os limites, as posições internas, a tipografia, os raios e os traços devem coincidir. O [estudo inicial](estudo-inicial.md) é uma referência histórica. Esta especificação prevalece sobre os valores antigos.

## Tipografia

Abra a [página de tipografia na galeria](index.html#tipografia) ou a página **15 · Tipografia** do FigCraft. Cada camada de texto está vinculada a um dos oito estilos da pasta **Sopro**. O primeiro número indica o tamanho da fonte e o segundo, a altura da linha.

| Estilo no FigCraft | Tamanho / linha | Peso | Onde usar |
| --- | --- | --- | --- |
| Sopro/Metadado | 12 / 16 px | 400 | Horário, origem do dado e texto de apoio |
| Sopro/Estado | 12 / 16 px | 600 | Situação, chip e cabeçalho compacto |
| Sopro/Corpo | 14 / 20 px | 400 | Parágrafo, valor digitado e célula de dados |
| Sopro/Ação | 14 / 20 px | 600 | Botão, rótulo de campo e aba ativa |
| Sopro/Seção | 16 / 24 px | 600 | Cabeçalho de cartão e grupo de campos |
| Sopro/Destaque | 18 / 24 px | 600 | Subtítulo e total do pedido |
| Sopro/Título | 24 / 32 px | 600 | Título de tela e indicador principal |
| Sopro/Exceção | 48 / 56 px | 600 | Código 404 |

![Escala de texto, formulário e valores no desktop](previas/tipografia-desktop-Claro.png)

**Números e documentos.** Usar algarismos tabulares da Inter (`tnum`) em colunas numéricas. Alinhar os valores à direita e manter a mesma precisão em toda a coluna. Se a moeda estiver no título, exibir só o valor em cada linha. Identificadores como CNPJ e número do pedido mantêm zeros à esquerda e pontuação.

**Formulários.** Manter o rótulo acima do campo. Combinar Ação no rótulo, Corpo no valor e Metadado na orientação. Permitir quebra de linha nas mensagens. Testar acentos e caracteres semelhantes, em especial zero e O, um, I maiúsculo e l minúsculo.

**Densidade.** A passagem de 32 para 36 ou 44 px altera a altura do controle. O texto de ação permanece em 14/20 px. No celular, empilhar campos e deixar o nome do item quebrar antes de comprimir o valor monetário. Conferir a [versão clara](previas/tipografia-mobile-Claro.png) e a [escura](previas/tipografia-mobile-Escuro.png) na mesma largura.

A Inter é a referência visual no FigCraft. A fonte do sistema continua sendo o padrão do framework. Antes de implementar, conferir novamente a largura de textos e números com a fonte efetivamente carregada.

## Iconografia

Abra a [galeria pesquisável](index.html#iconografia) ou a página **16 · Iconografia** no FigCraft. Os 32 desenhos vêm das funções de [ui/icons](../../ui/icons/icons.go). O construtor `icons.Icon(paths...)` recebe caminhos personalizados e fica fora da contagem. Os nomes dos componentes mestres na prancha clara seguem a pasta `Icones/` e o nome público em Go. As cópias vetoriais usadas nas telas são independentes.

![Catálogo de ícones do Sopro](previas/iconografia-desktop-Claro.png)

| Grupo | Funções |
| --- | --- |
| Navegação | `Menu`, `Home`, `ChevronLeft`, `ChevronRight`, `ChevronDown`, `FirstPage`, `LastPage`, `MoreVertical` |
| Ações | `Search`, `Filter`, `Plus`, `Pencil`, `Check`, `Close`, `Trash`, `Copy` |
| Trabalho | `User`, `Users`, `Bell`, `Calendar`, `Clock`, `Wallet`, `Chart`, `Grid` |
| Recursos | `File`, `Folder`, `Book`, `Code`, `Download`, `Drop`, `Sun`, `Moon` |

### Traço e tamanho

O arquivo de origem define uma grade de 24 × 24 unidades, traço 2, pontas e junções arredondadas, sem preenchimento. A cor acompanha o texto do controle. Os gradientes são exclusivos da superfície de escolha de cor. Na galeria, a busca reproduz os caminhos SVG e permite testar de 12 a 24 px.

| Contexto | Medida no desenho | Uso |
| --- | --- | --- |
| Marcador compacto | 12 px | Remover agrupamento |
| Cabeçalho da grade | 14 px | Filtro e opções da coluna |
| Navegação interna | 16 px | Expandir, recolher ou fechar |
| Botão e campo | 18 px | Busca, edição, inclusão e ações |
| Navegação principal | 20 px | Barra lateral e cabeçalho |
| Original | 24 px | Matriz editável |

O [CSS atual](../../ui/styles/ui.css) usa `1.3em` por padrão, com exceções para a grade. O desenho de 18 px aproxima os 18,2 px resultantes de uma fonte de 14 px. Aumentar a área de toque para 44 px preserva o tamanho do símbolo. Na grade, o menu de coluna usa `MoreVertical`, com traço reforçado. As marcas de ordenação são indicadores CSS internos. No envio de arquivos, usar `File`. Reservar `Drop` para aparência, `User` para a conta e `Users` para o cadastro de pessoas.

### Nome acessível

O SVG é decorativo e fica oculto da árvore de acessibilidade. O botão deve informar a ação, incluindo o registro quando houver várias linhas semelhantes.

```go
ui.IconButton(icons.Pencil()).Label("Editar pedido 1048")
```

### Revisão para a v0.4

Usar como base as pranchas de componentes existentes. As composições exemplificam a montagem das telas. Kanban, agenda de eventos, carrossel e bloqueio por perda de conexão continuam como propostas. A adoção do tema no produto depende da implementação e de testes de teclado, toque, zoom e idiomas no tutor. Conferir a relação com o [roteiro da versão](../v0.4-roadmap.md).

## O que já existe

[Tree](../../ui/tree.go), [Accordion](../../ui/accordion.go), [DatePicker](../../ui/datepicker.go), [DateTimePicker e TimePicker](../../ui/timepicker.go), [Calendar](../../ui/calendar.go) e [ColorPicker](../../ui/color.go) são bases disponíveis. A página 10 reúne o ajuste contínuo de saturação e brilho, a barra de matiz, o campo HEX e as amostras. O calendário de eventos, o Kanban e o carrossel são propostas. Na implementação, oferecer comandos para mover cartões sem arrastar e botões de avanço e retorno para o carrossel.

### Quando a conexão cair

Nas rotinas que exigem conexão, manter a tela e os dados preenchidos sob a camada escura. Exibir “Sem conexão”, bloquear cliques, atalhos e rolagem no fundo e manter o foco no diálogo. O clique externo e Esc não devem desbloquear a operação. Oferecer “Tentar agora” e repetir a verificação após cinco segundos. Anunciar a mudança de estado sem ler a contagem a cada segundo.

Só liberar a tela quando o servidor responder e a sessão for válida. Restaurar o foco e os dados locais. Se o envio de uma aprovação tiver sido interrompido, conferir o resultado no servidor antes de permitir novo envio. Preservar o funcionamento das telas que aceitam uso offline. A página 404 oferece retorno imediato. Ela não bloqueia a navegação.

## O que dá identidade ao Sopro

Na página 05, quatro indicadores, um cadastro e uma grade disputam a atenção. Na página 00, a pergunta é mais simples. **Qual pedido precisa de mim e o que vou aprovar?** As contagens ficam nas abas. O total fica sob a coluna de valores. Cliente, itens e frete aparecem juntos quando alguém escolhe um pedido.

A proposta aproveita os planos discretos do Primer e a hierarquia de controles do Fluent 2. O traço recorrente do Sopro é uma linha curta verde-petróleo junto ao contexto ativo. Na navegação, ela aponta o módulo. Na aba, delimita o recorte. Na grade, conecta o pedido ao detalhe. Fundo suave, posição e texto reforçam a indicação. O foco de teclado precisa de contorno próprio de 2 px, inclusive na linha atual.

O botão preenchido acompanha a tarefa. Com o detalhe aberto, **Aprovar pedido** tem prioridade e **Novo pedido** fica em segundo plano. Na consulta móvel, **Novo pedido** volta a ser a ação principal. A aprovação deve identificar pedido, cliente e valor antes de qualquer confirmação irreversível.

## Aplicação em pedidos

| Elemento | Escolha | Motivo |
| --- | --- | --- |
| Texto | 14 px no corpo, 12 px em metadados, 16 px no nome do cliente no celular | Manter os campos de comparação legíveis |
| Números | Algarismos tabulares, alinhamento à direita | Comparar casas decimais e conferir o total |
| Grade | 44 px por linha na consulta, 36 px na grade compacta | Dar espaço à seleção e permitir maior densidade em rotinas de teclado |
| Controles | 36 px no desktop, área de toque mínima proposta de 44 px no celular | Separar a dimensão do ícone da área acionável |
| Superfícies | Divisores de 1 px, cantos de 4–5 px, sem sombra no fluxo | Usar linhas para separar grupos e espaço para aproximar campos relacionados |

A marca orienta o tema. O verde-petróleo proposto para ações é **#00726E** no claro e **#007A75** no escuro. A inspiração vem do símbolo da logo. O verde-menta **#4FD1AC** destaca links e navegação no escuro. O texto branco sobre os dois preenchimentos tem contraste de 5,78:1 e 5,20:1, respectivamente. Esses valores cobrem apenas esses pares. O tema claro atual do framework usa **#0F766E**.

## Como a composição muda

- **Desktop de 1440 px** — A navegação ocupa 210 px. A grade mantém doze pedidos visíveis e o painel de 379 px detalha o registro atual. Mudar de linha deve preservar filtros, ordenação e rolagem. Seleção em lote com caixas de marcação é um estado separado.
- **Largura intermediária** — Recolher a navegação primeiro. Quando a grade perder espaço para cliente e total, abrir o detalhe em uma camada lateral. Devolver o foco à linha ao fechar.
- **Celular de 390 px** — Cada pedido ocupa duas linhas. Cliente e valor vêm primeiro, seguidos de código, data e situação. A ordenação continua disponível acima da lista. O detalhe ocupa a tela e mantém as ações perto do polegar. Ao voltar, restaurar a posição de leitura.
- **Conteúdo longo** — Permitir que nomes quebrem linha. Se o valor não couber, movê-lo inteiro para a linha seguinte. Evitar cortar centavos ou sobrepor o rodapé ao último campo.

## Relação com os componentes atuais

| Necessidade | Base existente | Decisão para uma futura implementação |
| --- | --- | --- |
| Navegação e contexto | [Admin](../../ui/admin), [layout](../../ui/layout.go) e [abas](../../ui/tabs.go) | Compor a tela com blocos independentes. Usar contagens do mesmo conjunto filtrado. |
| Lista e detalhe | [DataGrid](../../ui/grid.go), Toolbar e Detail | Detail expande a linha. O painel lateral da prancha exige composição própria ligada ao pedido atual. |
| Consulta abaixo de 768 px | DataGrid.Cards() e [ui.MD](../../ui/theme.go) | Cards empilha células com rótulos. O resumo em duas linhas é uma composição proposta. Prever ordenação externa quando o cabeçalho desaparecer. |
| Personalização | [Tema](../../ui/theme.go), [CSS atual](../../ui/styles/ui.css) e [ADR 0003](../adr/0003-theme-styling-and-admin-kit.md) | Manter os tokens públicos, os temas locais e a poda de CSS. Inter serve ao desenho. Usar a fonte do sistema na aplicação evita uma transferência adicional. |

## Critérios para avaliar o próximo protótipo

1. Encontrar os dois pedidos em análise, abrir o #1048 e conferir se R$ 4.600,00 mais R$ 80,00 correspondem ao total exibido.
2. Repetir a consulta com teclado e depois com toque. Voltar à lista sem perder o filtro nem a posição.
3. Verificar em 320 px, com zoom de 200%, nomes extensos e valores de sete dígitos. Testar também carregamento, busca vazia, falha de aprovação e navegação por leitor de tela.

