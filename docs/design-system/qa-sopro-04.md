# Sopro 0.4 · Auditoria do tutor

**Recomendação — manter a versão em homologação.** Há perda de foco visível no modo cartões e um defeito ao restabelecer a densidade automática. O tema básico está consistente na amostra.

## Qual versão foi testada

O Chrome abriu http://127.0.0.1:8086/ com o identificador **v0.4.0-dev · dc0b0fe+id2256**. O processo servia /tmp/sopro-new/site. O código local estava em **e7bf978**. A etiqueta não comprova quais alterações locais entraram no binário. Há diferenças entre os commits em marca padrão, cores, splash, documentação e testes. Recompilar a revisão identificada antes do aceite. Não substituí o servidor.

## Cobertura e interpretação

- [Matriz de páginas](qa-tutor.csv) — conferi os links contra as 107 entradas de docs/site/catalog.go. São 749 visitas em inglês nas larguras 320, 390, 768, 1024, 1280, 1440 e 1920 px, mais 107 em português a 390 px. Altura de 900 px. A coluna excesso mede, em pixels, o maior excesso horizontal do documento ou do conteúdo principal. Zero ainda permite recortes internos, menus fora de posição ou rolagem local intencional. A inspeção visual por captura foi amostral.
- Abri os 124 exemplos de código de 90 páginas. Testei o primeiro de cada página a 390 px e os demais a 1440. Em /ui/remote o segundo só abriu ao repetir depois do carregamento. Investigar deslocamento durante a chegada dos dados se recorrente. Não verifiquei a área de transferência nem compilei cada trecho.
- [Registro dos playgrounds](qa-playgrounds.csv) — 23 rotas, 100 controles por largura, 390 e 1440. Uma alteração cumulativa por controle na ordem do painel. Os 200 valores mudaram, 184 alteraram o código, 139 produziram diferença detectável nas prévias. A comparação considera classes, dimensões, cor de fundo, textos parciais e valores visíveis. O indicador falso não prova defeito. Propriedades condicionais, ações que exigem abrir um painel e mudanças puramente comportamentais precisam de teste específico. Não cobre todas as combinações.
- Chrome pela extensão com redimensionamento de viewport. O ponteiro continuou sendo de desktop. Sem emulação comprovada de toque, teclado virtual, leitor de tela, dispositivo físico, Firefox ou Safari. Tema escuro por amostra. Sem envio de arquivos nem operações destrutivas.
- go test -count=1 ./... passou em 27 pacotes com testes. O comando não inclui a suíte com tag browser. A interação no Chrome foi conduzida separadamente.

## Achados por prioridade

### P1 · Três posições de foco invisíveis na DataView

Em /ui/dataview a 390 px, na seção de filtros e totais, clique em Clear e pressione Tab quatro vezes. Account, City e Amount recebem foco dentro de uma linha de largura 1 px com clip-path inset(50%). A quarta parada chega ao filtro visível. Os três botões possuem tabIndex 0. Isso impede acompanhar onde a próxima ação será executada.

Em ui/styles/ui.css:1809, a primeira linha continua interativa ao ser recortada. Ver também ui/grid.go:571, ui/dataview.go em SortMany e docs/site/pages_dataview.go:63–68. Rever seleção geral e menus do mesmo cabeçalho. Oferecer ações equivalentes visíveis em cartões, preservar nomes e associações de colunas e tratar a troca de largura com foco dentro do cabeçalho. Aceite com Tab e Shift+Tab a 390, 767 e 768 px.

### P1 · AutoDensity deixa o tema preso na densidade anterior

Reprodução executada em Go contra o pacote local. Em ui/theme.go:125–129, o retorno antecipado mantém os tokens no tema.

```go
t := ui.NewTheme().Density(ui.Compact).Density(ui.AutoDensity)
fmt.Println(t.Get("density"))      // 0.8889 true
fmt.Println(t.Get("control-base")) // 36px true
```

O esperado é voltar à escolha do dispositivo. Cobrir também o mesmo ponteiro reaplicado com SetTheme, pois applied referencia o objeto mutável em ui/theme.go:136. Remover estilos antigos do DOM e verificar os escopos locais. Não confundir com um tema novo sem override, que já segue a media query.

### P2 · Alvos de toque menores que a proposta de 44 px

ui/styles/ui.css:84 escolhe 44 px por pointer coarse. Encolher a janela mantém 36 px com mouse. Mesmo com base 44, .sopro-btn--sm resulta em 40 px e .sopro-filter em 36 px. .sopro-day é fixo em 32 × 32 e .sopro-group-chip-remove em 20 × 20. Ver linhas 442, 1239, 1570 e 1962. Na DataView a 390 px com mouse, medi filtros de 28 px, botões de menu de 22 × 20 e remoção de grupo de 20 × 20. Verificar a região clicável real em dispositivo de toque. Preservar o tamanho do ícone e impedir sobreposição, sobretudo em sete colunas de calendário. Esta é uma meta do design Sopro.

### P2 · Excesso horizontal em cinco páginas

| Rota | 320 px | 390 px | Origem observada |
|---|---:|---:|---|
| /ui/shortcut | 92 | 22 | Campo com largura fixa de 360 em docs/site/comp_navigation.go:610 |
| /ui/sidebar | 83 | 13 | Trecho Sidebar(...).MobileDrawer(open).DrawerOnly() em docs/site/comp_admin.go:52. A miniatura também corta o conteúdo a 320 |
| /learn/forms | 26 | 0 | Botão Previous com título longo |
| /accessibility | 23 | 0 | Botão Previous com título longo |
| /recipes/fields | 7 | 0 | Botão Previous com título longo |

Em português a 390, as mesmas duas rotas excederam 22 e 13 px. O Chrome reservou 15 px para a barra vertical. Corrigir o texto inline, a largura do exemplo, a miniatura e os botões de docs/site/catalog.go:615–625. Preservar a rolagem independente de tabelas e código.

### P2 · Código e prévia da DataGrid divergem no estado vazio

Em /ui/grid restaure o exemplo e desative apenas With rows. A prévia exibe No customers e o código permanece idêntico. A renderização consulta s.rows em docs/site/comp_data.go:338, o gerador iniciado na linha 434 usa customers sem expressar a troca dos dados. Indicar que é uma simulação da entrada ou mostrar a coleção vazia no trecho gerado.

### P3 · Deixar explícitas as propriedades condicionais

Grid columns só mudou prévia e código em Grid. Disabled (Fieldset) respondeu em Fieldset. Sidebar side e Collapsed to icons responderam quando Navigation estava em Sidebar. Desabilitar ou explicar controles inativos. Em /splash a entrada QA foi inválida, #00726e apareceu no JSON. Language mudou a prévia sem mudar o arquivo, coerente com simulação do idioma do leitor. Em TimePicker a seta para baixo manteve 09:30, Tab foi a 09:45 e a seleção por clique atualizou o valor. Avaliar navegação por setas como melhoria.

## Evidências que devem ser preservadas

- Os 749 H1 em inglês mediram 24 px, peso 600 e entrelinha 32,16 px. No Button padrão da demonstração primária medi 36 px, raio 4, texto 14/20,02 e peso 600. Cores #00726E e #007A75. Painel com cantos superiores de 6 px. Barra de 60 e 56 px. A sidebar do tutor usa 250 px explicitamente em docs/site/main.go:148. O padrão do framework permanece 210. Registrar a exceção da documentação.
- DataView filtrou 500 para 100 registros por Porto, total 239450, e Clear restabeleceu 500 e 1230750. Ordenação desktop de Amount alternou crescente e decrescente. Edição abriu no campo Account e foi cancelada.
- Na DataGrid a seleção de Aurora Mills permaneceu ao passar por 390, 768, 767 e 390 px. Linha de 44 px em 768 e cartões em 767.
- Tree selecionou Taxes, Accordion abriu Shipping, Color aceitou #00726e. Em DatePicker e DateTimePicker, seta direita e Enter passaram de 21 a 22 de março de 2026, mantendo 14:30 no segundo. Dialog, BottomSheet e seletores fecharam com Escape e devolveram foco. Menu móvel abriu com foco no filtro e devolveu foco ao botão. A troca para português e tema escuro foi inspecionada no Button e as preferências foram restauradas.

O escopo é a implementação existente. Kanban, carrossel, calendário de eventos e bloqueio offline continuam propostas conforme o documento visual. A faixa do diálogo, o ponto do badge e a variante destrutiva contornada permanecem decisões registradas em implementation-progress.md.
