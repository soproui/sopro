# Estudo inicial de componentes

Registro da primeira proposta, correspondente às páginas 01–05. As regras e o CSS abaixo são hipóteses de projeto. Em caso de divergência, veja a [direção atual](sopro-ui-design-system.md).

## 1. Visão do Produto e Direção Visual

O **Sopro UI** é um framework declarativo em Go/WebAssembly (TinyGo-first, reativo por signals, sem Virtual DOM e sem dependências de frameworks JS) voltado exclusivamente para **software corporativo de alta produtividade**: ERPs, backoffices financeiros/fiscais, plataformas de operação logística e sistemas de gestão SaaS B2B. Não é voltado para landing pages ou sites institucionais.

A identidade visual **Flat & Clean** combina duas referências de engenharia de interface:
1. **GitHub Primer (Arquitetura Planar & Bordas de `1px`):** Hierarquia construída 100% por contraste sutil entre superfícies frias (`canvas`, `surface`, `subtle`, `hover`) e bordas estruturais nítidas de `1px solid`. Zero sombras decorativas no fluxo da página, zero gradientes, zero glassmorphism.
2. **Microsoft Fluent 2 Enterprise (Forma, Rigor e Densidade):** Cantos retos e discretos (`2px`, `4px`, `6px`), tipografia compacta e legível (`13px` base, `tabular-nums` em dados quantitativos), controles padronizados em `32px` (`28px` modo compacto), linhas enxutas de `DataGrid` (`34px`) e indicadores ativos precisos de `2px`.
3. **Identidade Oficial Sopro UI como Padrão (Customizável pelo Dev):** A cor primária padrão *out-of-the-box* nasce diretamente do DNA da marca **Sopro UI** — o **Sopro Teal (`#00726E`)**, o **Deep Pine do wordmark (`#04302E`)** e a brisa **Mint Breeze (`#4FD1AC` / `#5ED3A2`)** usada como destaque luminoso de alta legibilidade no Dark Mode. Qualquer desenvolvedor pode substituir a cor primária da sua aplicação em uma linha (`ui.SetTheme(ui.NewTheme().Primary("#0969da"))` ou `themes.Business()`), e todos os estados derivados recalculam automaticamente via `color-mix`.

### Princípios Inegociáveis
- **100% Flat no fluxo da página:** Cards, KPIs, barras, botões, inputs, accordions e tabelas têm `box-shadow: none`. Sombras (`--sopro-shadow-md` e `--sopro-shadow-lg`) existem **estritamente** em camadas flutuantes (`Dropdown`, `ContextMenu`, `Popover`, `Toast`, `CommandPalette`, `Dialog` e `FloatingWindow`) para separação óptica sobre conteúdo subjacente — sempre acompanhadas de `border: 1px solid var(--sopro-border)`.
- **Fim do visual "bolha" (`999px` / `50%`):** Remover pílulas saturadas de `Badge`, `Progress`, `Tab Badge` e círculos grandes de `Stepper`. `Switch`, `Radio`, `Spinner` e `Avatar` continuam circulares por convenção funcional universal de affordance; tags, badges, barras de progresso, chips e marcadores de etapa seguem geometria técnica (`2px` e `4px`).
- **Precisão numérica corporativa:** Toda coluna monetária, fiscal, data, código, contador, paginação e KPI utiliza `font-variant-numeric: tabular-nums`, com valores numéricos/monetários alinhados à direita (`text-align: end`).

---

## 2. Contratos Técnicos do Repositório Sopro (Obrigatório na Implementação)

Ao implementar esta proposta no código do Sopro, preserve rigorosamente os seguintes contratos arquiteturais (ver `docs/adr/0003-theme-styling-and-admin-kit.md`):

1. **API Pública Estável (`--sopro-*` e `data-sopro-scheme`):**
   - Mantenha todos os nomes públicos já existentes (`--sopro-primary`, `--sopro-primary-foreground`, `--sopro-background`, `--sopro-surface`, `--sopro-foreground`, `--sopro-muted`, `--sopro-subtle`, `--sopro-border`, `--sopro-danger`, `--sopro-success`, `--sopro-warning`, `--sopro-info`, `--sopro-overlay`, `--sopro-font-family`, `--sopro-font-mono`, `--sopro-font-size`, `--sopro-line-height`, `--sopro-radius-md`, `--sopro-border-width`, `--sopro-density`, `--sopro-shadow-sm`, `--sopro-shadow-md`, `--sopro-shadow-lg`, `--sopro-duration`, `--sopro-sidebar-width`).
   - Novos tokens semânticos (`-subtle`, `-border`, `-hover`, `-strong`, `--sopro-input-bg`, `--sopro-row-selected`, etc.) devem ter fallbacks derivados ou valores explícitos em `:root` e `[data-sopro-scheme="dark"]` de modo que `ui.SetTheme(ui.NewTheme().Primary("#..."))` em runtime continue funcionando sem recompilar o binário WebAssembly.
2. **Marcadores de Seleção de CSS (`/* @when ... */`):**
   - **Nunca remova nem quebre os comentários `/* @when sopro-... */`** em `ui/styles/ui.css` e `ui/admin/styles/admin.css`. O compilador `cmd/sopro build` utiliza esses marcadores para poda seletiva de CSS por classes referenciadas.
3. **Orçamento de Bytes (`./scripts/check-budgets.sh`):**
   - Mantenha as regras CSS enxutas, sem duplicação desnecessária, preservando os budgets Brotli de `hello`, `admin`, `crud` e `reference`.
4. **Acessibilidade (WCAG AA):**
   - Todo par texto/fundo ativo respeita contraste mínimo de **4.5:1** tanto em Light Mode quanto em Dark Mode. Foco de teclado (`:focus-visible`) permanece nítido (`2px solid var(--sopro-focus)`) em todos os controles interativos.

---

## 3. Especificação Completa de Design Tokens

### 3.1. Cores — Superfícies, Bordas, Textos, Primária e Semânticas

| Grupo | Variável CSS | Light Mode | Dark Mode | Papel na Interface |
|---|---|---|---|---|
| **Superfícies** | `--sopro-background` | `#F6F8FA` | `#0D1117` | Fundo base (canvas) da aplicação/página |
| | `--sopro-surface` | `#FFFFFF` | `#161B22` | Superfície plana principal: Cards, Sidebar, AppBar, DataGrid, Dialog |
| | `--sopro-subtle` | `#F0F3F6` | `#1C2128` | Cabeçalho fixo do DataGrid, header/footer de Card, toolbars, trilhos |
| | `--sopro-surface-hover` | `#EEF1F4` | `#21262D` | Hover discreto de linhas de tabela, botões secundários/ghost e menus |
| | `--sopro-surface-muted` | `#E6EAEF` | `#262C36` | Estado pressionado (`:active`) neutro e superfície de Tooltip no Dark |
| | `--sopro-input-bg` | `#FFFFFF` | `#0D1117` | Fundo de `Input`, `Select`, `Textarea` e `Combobox` (recuado no Dark) |
| | `--sopro-disabled-bg` | `#F6F8FA` | `#161B22` | Fundo de controles desabilitados |
| **Bordas (`1px`)** | `--sopro-border` | `#D0D7DE` | `#30363D` | Borda estrutural padrão (`1px solid`) de Cards, DataGrid, Inputs, Bars |
| | `--sopro-border-muted` | `#E6EAEF` | `#21262D` | Divisórias horizontais internas de linhas do DataGrid e listas |
| | `--sopro-border-strong` | `#8C959F` | `#484F58` | Hover de `Input`/`Select`, borda de `Checkbox`/`Radio` e dropzone |
| **Textos** | `--sopro-foreground` | `#1F2328` | `#E6EDF3` | Texto principal de alta legibilidade (contraste > 13.8:1) |
| | `--sopro-muted` | `#59636E` | `#8B949E` | Texto secundário, títulos de coluna `th`, descrições e metadados |
| | `--sopro-fg-subtle` | `#6E7781` | `#7D8590` | Placeholders, contadores discretos e dicas terciárias (>= 4.55:1 AA) |
| | `--sopro-fg-disabled` | `#656D76` | `#8B949E` | Texto de elementos `:disabled` (combinado a `opacity: 0.6`) |
| **Primária (Sopro Teal — Padrão)** | `--sopro-primary` | `#00726E` | `#007A75` | Preenchimento sólido principal extraído da logo Sopro (AA >= 5.20:1 com `#FFFFFF`; customizável via `ui.SetTheme`) |
| | `--sopro-primary-hover` | `#005A57` | `#006662` | Hover do botão primário (contraste >= 6.83:1 com `#FFFFFF`) |
| | `--sopro-primary-active` | `#04302E` | `#00524E` | Estado `:active` do botão primário (tom Deep Pine do wordmark Sopro) |
| | `--sopro-primary-foreground` | `#FFFFFF` | `#FFFFFF` | Texto e ícones sobre `--sopro-primary` |
| | `--sopro-primary-text` | `#006A66` | `#4FD1AC` | Links, item ativo de navegação, aba ativa, `--sopro-focus` (brisa Mint Breeze no Dark, AAA 9.1:1) |
| | `--sopro-primary-subtle` | `#DFF5F2` | `#0F2928` | Fundo suave de item ativo na Sidebar, paginação ativa e range de data |
| | `--sopro-primary-border` | `#7BD4C8` | `#1A5652` | Borda sutil de seleção ativa e marcador do dia atual no calendário |
| | `--sopro-row-selected` | `#ECF9F7` | `#102325` | Fundo de linha selecionada ou em edição inline no `DataGrid` |
| **Success** | `--sopro-success` | `#1A7F37` | `#3FB950` | Texto/ícone de status positivo (homologado, pago, ativo) |
| | `--sopro-success-subtle` | `#DAFBE1` | `#12261E` | Fundo suave de `Badge` e `Alert` de sucesso |
| | `--sopro-success-border` | `#82E596` | `#235D33` | Borda `1px` de `Badge` e `Alert` de sucesso |
| **Warning** | `--sopro-warning` | `#7D4E00` | `#E3B341` | Texto/ícone de atenção/pendência (contraste >= 6.4:1 sobre subtle) |
| | `--sopro-warning-subtle` | `#FFF8C5` | `#272115` | Fundo suave de `Badge` e `Alert` de alerta |
| | `--sopro-warning-border` | `#D4A72C` | `#634813` | Borda `1px` de `Badge` e `Alert` de alerta |
| **Danger** | `--sopro-danger` | `#CF222E` | `#C9302C` | Preenchimento sólido destrutivo (`Button Danger` com texto `#FFFFFF`) |
| | `--sopro-danger-fg` | `#C21E29` | `#FF7B72` | Mensagem de erro, borda `aria-invalid="true"` e texto de `Badge` erro |
| | `--sopro-danger-subtle` | `#FFEBE9` | `#2D1619` | Fundo suave de `Badge` e `Alert` de erro |
| | `--sopro-danger-border` | `#FFACA6` | `#6E282B` | Borda `1px` de `Badge` e `Alert` de erro |
| **Info** | `--sopro-info` | `#0969DA` | `#58A6FF` | Texto/ícone informativo |
| | `--sopro-info-subtle` | `#DDF4FF` | `#13233A` | Fundo suave informativo |
| | `--sopro-info-border` | `#80CCFF` | `#1F4B8E` | Borda `1px` informativa |
| **Neutral Badge** | `--sopro-neutral-fg` | `#424A53` | `#B1BAC4` | Texto de `Badge` neutro / técnico |
| | `--sopro-neutral-subtle` | `#EFF2F5` | `#21262D` | Fundo suave de `Badge` neutro |
| | `--sopro-neutral-border` | `#D0D7DE` | `#30363D` | Borda `1px` de `Badge` neutro |
| **Overlay** | `--sopro-overlay` | `rgb(31 35 40 / 0.40)` | `rgb(1 4 9 / 0.65)` | Backdrop de `<dialog>` modal e drawer mobile |

---

### 3.2. Escala Tipográfica (Compacta & Nítida)

- **Família Sans-Serif (`--sopro-font-family`):** `"Inter", system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`
- **Família Monoespaçada (`--sopro-font-mono`):** `ui-monospace, SFMono-Regular, Menlo, Consolas, monospace`
- **Pesos Permitidos:** `400` (regular), `500` (`--sopro-font-weight-medium` — botões, labels, abas), `600` (`--sopro-font-weight-bold` — cabeçalhos, títulos, totais). **Não usar pesos `700`–`900`.**

| Token / Nível | Tamanho | Line-Height | Peso | Aplicação |
|---|---|---|---|---|
| `--sopro-text-xs` | `12px` | `16px` (`1.33`) | `500` / `600` | Labels de formulário, `th` de tabelas, `Badge`, helper/error, códigos mono |
| `--sopro-font-size` (Base) | `13px` | `20px` (`1.5`) | `400` / `500` | Corpo padrão do sistema, células `td`, `Button`, `Input`, `Select`, `NavItem` |
| `--sopro-text-md` | `14px` | `20px` (`1.43`) | `600` | Títulos de `Card`, `Dialog`, `Brand` na Sidebar, cabeçalhos de seção |
| `--sopro-text-lg` | `18px` | `24px` (`1.33`) | `600` | Título principal de página (`admin.PageHeader` / `h1`) |
| `--sopro-text-xl` | `22px` | `28px` (`1.27`) | `600` | Números principais de cards de KPI (`tabular-nums`) |

---

### 3.3. Raios, Bordas, Alturas, Paddings e Sombras

| Dimensão | Token CSS | Valor Base (`density = 1`) | Aplicação |
|---|---|---|---|
| **Borda Padrão** | `--sopro-border-width` | `1px` | Todas as bordas estruturais (`solid`) |
| **Foco Teclado** | `outline` | `2px solid var(--sopro-focus)` | `outline-offset: 2px` em botões/inputs (`-2px` dentro de células/listas) |
| **Raio Interno / Tag** | `--sopro-radius-sm` | `2px` (`radius-md * 0.5`) | `Badge`, `Chip`, `Checkbox`, `Progress`, `Skeleton`, `Tooltip`, célula de dia |
| **Raio de Controle** | `--sopro-radius-md` | `4px` | `Button`, `Input`, `Select`, `Textarea`, `NavItem`, `Dropdown`, `Alert`, `Toast` |
| **Raio de Container** | `--sopro-radius-lg` | `6px` (`radius-md * 1.5`) | `Card`, frame do `DataGrid`, `Dialog`, `CommandPalette`, `Accordion`, `Tree` |
| **Altura Compacta** | `--sopro-control-height-sm` | `28px` | Botões `.sopro-btn--sm`, filtros de toolbar, paginação, linhas de `Tree`, slots de `TimePicker` |
| **Altura Padrão** | `--sopro-control-height` | `32px` | `Button`, `Input`, `Select`, `NavItem`, `Tab`, `MenuItem` |
| **Altura Ampla** | `--sopro-control-height-lg` | `36px` | `.sopro-btn--lg`, header de `Accordion` |
| **Linha de DataGrid** | `--sopro-row-height` | `34px` (`32px`–`36px`) | Header fixo e linhas de dados do `DataGrid` e `Table` |
| **Altura da Topbar** | `--sopro-appbar-height` | `48px` | `admin.AppBar` e cabeçalho de marca da `Sidebar` |
| **Largura da Sidebar** | `--sopro-sidebar-width` | `240px` | `admin.Sidebar` expandida (colapsada: `52px`) |
| **Padding de Controle** | `--sopro-control-padding` | `12px` | Padding horizontal padrão de botões e inputs (`8px` na versão `sm`) |
| **Grid de Espaçamento** | `--sopro-space` | Múltiplos de `4px` | `4px`, `8px`, `12px`, `16px`, `20px`, `24px`, `32px` |
| **Sombra Superfície** | `--sopro-shadow-sm` | `none` | **Zero sombra** em cards e elementos planos |
| **Sombra Menu/Popover** | `--sopro-shadow-md` | Light: `0 8px 24px rgb(31 35 40 / 0.12)`<br>Dark: `0 8px 24px rgb(1 4 9 / 0.48)` | Somente `Dropdown`, `Popover`, `Combobox` list e `Toast` |
| **Sombra Modal** | `--sopro-shadow-lg` | Light: `0 16px 32px rgb(31 35 40 / 0.16)`<br>Dark: `0 16px 32px rgb(1 4 9 / 0.60)` | Somente `Dialog`, `CommandPalette`, `FloatingWindow` e Drawer mobile |
| **Transição** | `--sopro-duration` | `120ms` | Transições discretas e rápidas (`0s` com `prefers-reduced-motion`) |

---

## 4. Bloco CSS Base de Tokens (`ui/styles/ui.css`)

> **Nota sobre Temas Dinâmicos (`ui.SetTheme`):** Para que `ui.NewTheme().Primary("#...")` continue recalculando tons derivados automaticamente em runtime quando o desenvolvedor sobrescrever apenas `--sopro-primary`, declare os tokens derivados com `color-mix` ou variáveis dedicadas conforme abaixo.

```css
/* ---- Tokens: light scheme and scale (Sopro Brand Default + Fluent 2 + Primer Flat) ---- */
:root {
  --sopro-primary: #00726e;
  --sopro-primary-foreground: #ffffff;
  --sopro-background: #f6f8fa;
  --sopro-surface: #ffffff;
  --sopro-foreground: #1f2328;
  --sopro-muted: #59636e;
  --sopro-fg-subtle: #6e7781;
  --sopro-fg-disabled: #656d76;
  --sopro-subtle: #f0f3f6;
  --sopro-surface-hover: #eef1f4;
  --sopro-surface-muted: #e6eaef;
  --sopro-input-bg: #ffffff;
  --sopro-disabled-bg: #f6f8fa;

  --sopro-border: #d0d7de;
  --sopro-border-muted: #e6eaef;
  --sopro-border-strong: #8c959f;

  --sopro-danger: #cf222e;
  --sopro-danger-fg: #c21e29;
  --sopro-danger-subtle: #ffebe9;
  --sopro-danger-border: #ffaca6;

  --sopro-success: #1a7f37;
  --sopro-success-subtle: #dafbe1;
  --sopro-success-border: #82e596;

  --sopro-warning: #7d4e00;
  --sopro-warning-subtle: #fff8c5;
  --sopro-warning-border: #d4a72c;

  --sopro-info: #0969da;
  --sopro-info-subtle: #ddf4ff;
  --sopro-info-border: #80ccff;

  --sopro-neutral-fg: #424a53;
  --sopro-neutral-subtle: #eff2f5;
  --sopro-neutral-border: #d0d7de;

  --sopro-overlay: rgb(31 35 40 / 0.40);

  --sopro-font-family: "Inter", system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
  --sopro-font-mono: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  --sopro-font-size: 13px;
  --sopro-text-xs: 12px;
  --sopro-text-md: 14px;
  --sopro-text-lg: 18px;
  --sopro-text-xl: 22px;
  --sopro-line-height: 1.5;
  --sopro-font-weight-regular: 400;
  --sopro-font-weight-medium: 500;
  --sopro-font-weight-bold: 600;

  --sopro-radius-md: 4px;
  --sopro-border-width: 1px;
  --sopro-density: 1;
  --sopro-sidebar-width: 240px;

  --sopro-shadow-sm: none;
  --sopro-shadow-md: 0 8px 24px rgb(31 35 40 / 0.12);
  --sopro-shadow-lg: 0 16px 32px rgb(31 35 40 / 0.16);
  --sopro-duration: 120ms;
  --sopro-z-appbar: 100;
  --sopro-z-menu: 200;
  --sopro-z-drawer: 300;

  color-scheme: light;
  background: var(--sopro-background);
  color: var(--sopro-foreground);
  font-family: var(--sopro-font-family);
  font-size: var(--sopro-font-size);
  line-height: var(--sopro-line-height);
}

[data-sopro-scheme="dark"] {
  --sopro-primary: #007a75;
  --sopro-primary-foreground: #ffffff;
  --sopro-primary-accent: #4fd1ac; /* Sopro Mint Breeze for high-contrast dark mode text/focus */
  --sopro-background: #0d1117;
  --sopro-surface: #161b22;
  --sopro-foreground: #e6edf3;
  --sopro-muted: #8b949e;
  --sopro-fg-subtle: #7d8590;
  --sopro-fg-disabled: #8b949e;
  --sopro-subtle: #1c2128;
  --sopro-surface-hover: #21262d;
  --sopro-surface-muted: #262c36;
  --sopro-input-bg: #0d1117;
  --sopro-disabled-bg: #161b22;

  --sopro-border: #30363d;
  --sopro-border-muted: #21262d;
  --sopro-border-strong: #484f58;

  --sopro-danger: #c9302c;
  --sopro-danger-fg: #ff7b72;
  --sopro-danger-subtle: #2d1619;
  --sopro-danger-border: #6e282b;

  --sopro-success: #3fb950;
  --sopro-success-subtle: #12261e;
  --sopro-success-border: #235d33;

  --sopro-warning: #e3b341;
  --sopro-warning-subtle: #272115;
  --sopro-warning-border: #634813;

  --sopro-info: #58a6ff;
  --sopro-info-subtle: #13233a;
  --sopro-info-border: #1f4b8e;

  --sopro-neutral-fg: #b1bac4;
  --sopro-neutral-subtle: #21262d;
  --sopro-neutral-border: #30363d;

  --sopro-overlay: rgb(1 4 9 / 0.65);
  --sopro-shadow-sm: none;
  --sopro-shadow-md: 0 8px 24px rgb(1 4 9 / 0.48);
  --sopro-shadow-lg: 0 16px 32px rgb(1 4 9 / 0.60);
  color-scheme: dark;
}

/* Derived tokens recomputed on :root, [data-sopro-scheme] and .sopro-theme so
 * runtime ui.SetTheme(ui.NewTheme().Primary(...)) updates accents everywhere.
 * When --sopro-primary is overridden on an element, color-mix derives the
 * matching hover, text, subtle, border and row-selected states automatically. */
:root, [data-sopro-scheme], .sopro-theme {
  --sopro-radius-sm: calc(var(--sopro-radius-md) * 0.5);
  --sopro-radius-lg: calc(var(--sopro-radius-md) * 1.5);
  --sopro-control-height: calc(32px * var(--sopro-density));
  --sopro-control-height-sm: calc(28px * var(--sopro-density));
  --sopro-control-height-lg: calc(36px * var(--sopro-density));
  --sopro-control-padding: calc(12px * var(--sopro-density));
  --sopro-row-height: calc(34px * var(--sopro-density));
  --sopro-appbar-height: calc(48px * var(--sopro-density));
  --sopro-primary-hover: color-mix(in srgb, var(--sopro-primary) 82%, #000000);
  --sopro-primary-active: color-mix(in srgb, var(--sopro-primary) 65%, #000000);
  --sopro-primary-text: color-mix(in srgb, var(--sopro-primary) 92%, var(--sopro-foreground));
  --sopro-primary-subtle: color-mix(in srgb, var(--sopro-primary) 13%, var(--sopro-surface));
  --sopro-primary-border: color-mix(in srgb, var(--sopro-primary) 42%, var(--sopro-border));
  --sopro-row-selected: color-mix(in srgb, var(--sopro-primary) 8%, var(--sopro-surface));
  --sopro-focus: var(--sopro-primary-text);
}
[data-sopro-scheme="dark"] {
  /* In dark mode, lift primary-text toward white/mint so links, focus rings
   * and active navigation maintain >= 7:1 contrast on #161b22 even when the
   * developer sets a dark corporate --sopro-primary for button fills. */
  --sopro-primary-text: color-mix(in srgb, var(--sopro-primary-accent, var(--sopro-primary)) 68%, #e6edf3);
  --sopro-primary-subtle: color-mix(in srgb, var(--sopro-primary-text) 15%, var(--sopro-surface));
  --sopro-primary-border: color-mix(in srgb, var(--sopro-primary-text) 38%, var(--sopro-border));
  --sopro-row-selected: color-mix(in srgb, var(--sopro-primary-text) 9%, var(--sopro-surface));
  --sopro-focus: var(--sopro-primary-text);
}
```
*(Repita o conjunto dark dentro de `@media (prefers-color-scheme: dark) { [data-sopro-scheme="system"] { ... } }` e o conjunto light em `[data-sopro-scheme="light"]:not(:root)` para manter paridade total com a estrutura atual de `ui.css`.)*

---

## 5. Diretrizes Detalhadas por Componente (Catálogo Completo do Sopro)

### 5.1. `Card` (`.sopro-card`)
- **Visual:** 100% flat (`box-shadow: none`), `background: var(--sopro-surface)`, `border: var(--sopro-border-width) solid var(--sopro-border)`, `border-radius: var(--sopro-radius-lg)` (`6px`), `--pd: calc(16px * var(--sopro-density))`.
- **Anatomia estruturada (quando composto com header/footer):**
  - Header: `padding: 12px 16px`, título em `14px` / `600`, separado do corpo por `border-bottom: 1px solid var(--sopro-border-muted)` (ou fundo `--sopro-subtle` com `1px solid var(--sopro-border)` em cards de formulário técnico).
  - Footer opcional: `padding: 10px 16px`, `background: var(--sopro-subtle)`, `border-top: 1px solid var(--sopro-border-muted)`.

### 5.2. `Button` & `IconButton` (`.sopro-btn`)
- **Geometria:** `height: var(--sopro-control-height)` (`32px`), `padding: 0 var(--sopro-control-padding)` (`0 12px`), `border-radius: var(--sopro-radius-md)` (`4px`), `font-size: 13px`, `font-weight: 500`, `gap: 6px`.
- **Tamanhos:**
  - `.sopro-btn--sm`: `height: var(--sopro-control-height-sm)` (`28px`), `padding: 0 calc(8px * var(--sopro-density))`, `font-size: var(--sopro-text-xs)` (`12px`).
  - `.sopro-btn--lg`: `height: var(--sopro-control-height-lg)` (`36px`), `padding: 0 calc(14px * var(--sopro-density))`, `font-size: 14px`.
  - `.sopro-btn--icon`: `aspect-ratio: 1; padding: 0` (`32×32px` ou `28×28px` no `--sm`).
- **Variantes:**
  - **Secondary / Default (`.sopro-btn`):** `background: var(--sopro-surface)`, `border: 1px solid var(--sopro-border)`, `color: var(--sopro-foreground)`. Hover: `background: var(--sopro-surface-hover)`, `border-color: var(--sopro-border-strong)`.
  - **Primary (`.sopro-btn--primary`):** `background: var(--sopro-primary)`, `border-color: transparent`, `color: var(--sopro-primary-foreground)`. Hover: `background: var(--sopro-primary-hover)`.
  - **Ghost / Subtle (`.sopro-btn--ghost`):** `background: transparent`, `border-color: transparent`, `color: var(--sopro-foreground)`. Hover: `background: var(--sopro-surface-hover)`.
  - **Danger (`.sopro-btn--danger`):** `background: var(--sopro-danger)`, `border-color: transparent`, `color: #ffffff`. Hover: `color-mix(in srgb, var(--sopro-danger) 86%, #000000)`.
  - **Disabled (`:disabled`):** `opacity: 0.6; cursor: not-allowed`.

### 5.3. `Badge` / `Status` (`.sopro-badge` — Estilo GitHub Primer)
- **Mudança estrutural:** Substituir o visual de pílula sólida (`border-radius: 999px`) por tag técnica plana com fundo suave, borda sutil de `1px` e texto forte:
  - `height: 20px`, `min-width: 20px`, `padding: 0 6px`, `border-radius: var(--sopro-radius-sm)` (`2px`), `font-size: var(--sopro-text-xs)` (`12px`), `font-weight: 500`, `line-height: 1`, `font-variant-numeric: tabular-nums`.
  - **Default / Neutral:** `background: var(--sopro-neutral-subtle)`, `border: 1px solid var(--sopro-neutral-border)`, `color: var(--sopro-neutral-fg)`.
  - **Primary:** `background: var(--sopro-primary-subtle)`, `border: 1px solid var(--sopro-primary-border)`, `color: var(--sopro-primary-text)`.
  - **Success:** `background: var(--sopro-success-subtle)`, `border: 1px solid var(--sopro-success-border)`, `color: var(--sopro-success)`.
  - **Warning:** `background: var(--sopro-warning-subtle)`, `border: 1px solid var(--sopro-warning-border)`, `color: var(--sopro-warning)`.
  - **Danger:** `background: var(--sopro-danger-subtle)`, `border: 1px solid var(--sopro-danger-border)`, `color: var(--sopro-danger-fg)`.
  - **Info:** `background: var(--sopro-info-subtle)`, `border: 1px solid var(--sopro-info-border)`, `color: var(--sopro-info)`.

### 5.4. Formulários (`Input`, `Select`, `Textarea`, `Field`, `Checkbox`, `Radio`, `Switch`, `InputGroup`, `Fieldset`)
- **`Field` & `Label` (`.sopro-field`, `.sopro-label`, `.sopro-help`, `.sopro-field-error`):**
  - `gap: 4px`; `.sopro-label` em `12px` (`--sopro-text-xs`), `font-weight: 500`, `color: var(--sopro-foreground)`; `.sopro-help` em `12px` `--sopro-muted`; `.sopro-field-error` e `.sopro-required` em `12px` `--sopro-danger-fg`.
- **`Input`, `Select`, `Textarea` (`.sopro-input`, `.sopro-select`, `.sopro-textarea`):**
  - `height: var(--sopro-control-height)` (`32px`), `padding: 0 var(--sopro-control-padding)` (`0 12px`), `border: 1px solid var(--sopro-border)`, `border-radius: var(--sopro-radius-md)` (`4px`), `background: var(--sopro-input-bg)`, `color: var(--sopro-foreground)`.
  - Placeholder: `color: var(--sopro-fg-subtle); opacity: 1`.
  - Hover: `border-color: var(--sopro-border-strong)`.
  - Focus (`:focus-visible`): `border-color: var(--sopro-focus); outline: 1px solid var(--sopro-focus); outline-offset: 0` (anel interno/aderente de `2px` totais estilo Primer/Fluent, sem sombra borrada e sem deslocar layout).
  - Error (`[aria-invalid="true"]`): `border-color: var(--sopro-danger-fg)`.
  - Read-only / Disabled: `[readonly]` com `background: var(--sopro-subtle)` (exceto `.sopro-date-input[readonly]`); `:disabled` com `background: var(--sopro-disabled-bg); color: var(--sopro-fg-disabled); opacity: 0.65`.
  - `Textarea`: `min-height: calc(var(--sopro-control-height) * 2)` (`64px`), `padding: 8px 12px`.
- **`Checkbox`, `Radio` & `Switch`:**
  - `.sopro-checkbox`: `16px × 16px`, `border-radius: var(--sopro-radius-sm)` (`2px`), `border: 1px solid var(--sopro-border-strong)`, `background: var(--sopro-input-bg)`; `:checked` com `background: var(--sopro-primary); border-color: var(--sopro-primary)`.
  - `.sopro-radio`: `16px × 16px`, `border-radius: 50%`.
  - `.sopro-switch`: `width: 32px; height: 18px; border-radius: 999px` (ou `4px` técnico), fundo inativo `--sopro-border-strong`, ativo `--sopro-primary`.
- **`InputGroup` & `ControlRow` (`.sopro-input-group`, `.sopro-input-prefix`, `.sopro-control-row`):**
  - Prefixo/sufixo com `background: var(--sopro-subtle)`, `color: var(--sopro-muted)`, `font-size: 12px`, `border: 1px solid var(--sopro-border)` e junção seca (`margin-inline-start: -1px`, cantos internos `0`).
  - `.sopro-input--currency`: `text-align: end; font-variant-numeric: tabular-nums`.
- **Edge / Floating Label (`.sopro-field--edge`):**
  - `::before` do `.sopro-label` cobre a linha do input com `background: var(--sopro-input-bg)`.

### 5.5. `Combobox` & `MultiSelect` (`.sopro-combo`, `.sopro-chip`)
- `.sopro-combo-box`: `min-height: var(--sopro-control-height)` (`32px`), `padding: 3px 6px`, `background: var(--sopro-input-bg)`, `border-radius: 4px`.
- `.sopro-chip`: `height: 22px`, `padding-inline: 6px 2px`, `border-radius: var(--sopro-radius-sm)` (`2px`), `background: var(--sopro-subtle)`, `border: 1px solid var(--sopro-border)`, `font-size: 12px`, `line-height: 1.4`.
- `.sopro-combo-list`: `padding: 4px`, `border: 1px solid var(--sopro-border)`, `border-radius: 4px`, `background: var(--sopro-surface)`, `box-shadow: var(--sopro-shadow-md)`. Opções com `padding: 5px 8px`, `border-radius: 2px`, hover `--sopro-surface-hover`, selecionada com `background: var(--sopro-primary-subtle); color: var(--sopro-primary-text); font-weight: 600`.

### 5.6. `DatePicker`, `Calendar`, `RangePicker` & `TimePicker`
- **Calendário (`.sopro-calendar-inline`, `.sopro-calendar-grid`, `.sopro-day`):**
  - `.sopro-calendar-inline`: `padding: 12px`, `border: 1px solid var(--sopro-border)`, `border-radius: var(--sopro-radius-lg)` (`6px`), `background: var(--sopro-surface)`, `box-shadow: none`.
  - `.sopro-calendar-grid th`: `font-size: 12px`, `font-weight: 600`, `color: var(--sopro-muted)`.
  - `.sopro-day`: `width: 32px; height: 28px`, `border-radius: var(--sopro-radius-sm)` (`2px`), `font-size: 12px`, `font-variant-numeric: tabular-nums`.
    - Hover: `background: var(--sopro-surface-hover)`.
    - `[aria-current="date"]` (hoje): `border-color: var(--sopro-primary-border); color: var(--sopro-primary-text); font-weight: 600`.
    - `.is-selected`: `background: var(--sopro-primary); color: var(--sopro-primary-foreground); border-color: transparent; font-weight: 600`.
    - `.is-in-range`: `background: var(--sopro-primary-subtle); color: var(--sopro-primary-text); border-radius: 0`.
- **`TimePicker` (`.sopro-time-list`, `.sopro-time`):**
  - Itens de `28px` (`font-variant-numeric: tabular-nums`), item selecionado `[aria-pressed="true"]` com `background: var(--sopro-primary-subtle); color: var(--sopro-primary-text); font-weight: 600; box-shadow: inset 2px 0 0 var(--sopro-primary-text)`.

### 5.7. `Table`, `DataGrid`, `Pagination`, Agrupamento e Edição Inline
- **Frame (`.sopro-datagrid-frame`):**
  - `border: 1px solid var(--sopro-border)`, `border-radius: var(--sopro-radius-lg)` (`6px`), `background: var(--sopro-surface)`, `box-shadow: none`.
  - `--sopro-datagrid-head`: `var(--sopro-subtle)` (substituindo `color-mix` pesado com `foreground` para manter o cabeçalho limpo e suave como no GitHub Primer).
  - `--sopro-datagrid-line`: `var(--sopro-border)`.
- **Toolbar & Paginação (`.sopro-datagrid-bar`, `.sopro-pagination`):**
  - `padding: 8px 12px`, `background: var(--sopro-subtle)`, divisória de `1px solid var(--sopro-border)`.
  - Botões de página `.sopro-pagination-page`: `min-width: 28px; height: 28px`, `border-radius: 4px`, `font-size: 12px`, `tabular-nums`. Página atual `[aria-current="page"]`: `background: var(--sopro-primary-subtle); border: 1px solid var(--sopro-primary-border); color: var(--sopro-primary-text); font-weight: 600`.
- **Cabeçalho Fixo (`thead th`):**
  - `height: var(--sopro-row-height)` (`34px`), `padding: 0 12px`, `background: var(--sopro-subtle)`, `color: var(--sopro-muted)`, `font-size: var(--sopro-text-xs)` (`12px`), `font-weight: 600`, `border-bottom: 1px solid var(--sopro-border)`. Coluna ordenada (`[aria-sort]`) usa `color: var(--sopro-foreground)`.
- **Linhas e Células (`tbody td`):**
  - `height: var(--sopro-row-height)` (`34px`), `padding: 0 12px` (ou `padding: 6px 12px` quando houver conteúdo multilinhas), `border-bottom: 1px solid var(--sopro-border-muted)`, `font-size: 13px`, `font-variant-numeric: tabular-nums`.
  - Hover: `background: var(--sopro-surface-hover)`.
  - Linha selecionada (`.is-selected td`): `background: var(--sopro-row-selected)`.
  - Alinhamento numérico (`.sopro-cell--end`): `text-align: end`.
- **Agrupamento & Edição Inline (`.sopro-datagrid-groups`, `.sopro-group-chip`, `.sopro-editcell`, `.sopro-rowedit`):**
  - `.sopro-group-chip` e `.sopro-datagrid-group-count`: `border-radius: var(--sopro-radius-sm)` (`2px`) em vez de `999px`.
  - `.sopro-editcell-input`, `.sopro-rowedit-input` e `.sopro-filter`: `height: 26px`, `border-radius: 2px`–`4px`, linha em edição com `background: var(--sopro-row-selected)`.

### 5.8. `Accordion` & `Tree`
- **`.sopro-accordion`:** `border: 1px solid var(--sopro-border)`, `border-radius: var(--sopro-radius-lg)` (`6px`), `background: var(--sopro-surface)`, `box-shadow: none`. `.sopro-accordion-item + .sopro-accordion-item` com `border-top: 1px solid var(--sopro-border-muted)`. `.sopro-accordion-trigger` com `min-height: 36px; padding: 8px 16px`, hover `var(--sopro-surface-hover)`, item aberto `.is-open .sopro-accordion-trigger` com `background: var(--sopro-subtle); border-bottom: 1px solid var(--sopro-border-muted)`.
- **`.sopro-tree`:** `.sopro-tree-row` com `min-height: 28px`, `border-radius: 4px`, hover `var(--sopro-surface-hover)`; `.sopro-tree-item[aria-selected="true"] > .sopro-tree-row` com `background: var(--sopro-primary-subtle); color: var(--sopro-primary-text); font-weight: 600; box-shadow: inset 2px 0 0 var(--sopro-primary-text)`.

### 5.9. `Tabs`, `Workspace Tabs` & `Stepper`
- **`.sopro-tabs`:** `.sopro-tab` com `height: 32px`, `padding: 0 12px`, `color: var(--sopro-muted)`; `.sopro-tab.is-active` com `border-block-end: 2px solid var(--sopro-primary-text); color: var(--sopro-primary-text); font-weight: 600`.
- **`.sopro-tab-badge`:** `border-radius: var(--sopro-radius-sm)` (`2px`), `border: 1px solid var(--sopro-border)`, `background: var(--sopro-subtle)`, `font-size: 11px`, `tabular-nums`.
- **`.sopro-tab-unsaved::before`:** `6px × 6px`, `background: var(--sopro-warning)`.
- **`.sopro-stepper`:** `.sopro-step-mark` de **`24px × 24px`**, **`border-radius: var(--sopro-radius-md)` (`4px`)** (substituindo `50%`), `border-width: 1px`, `font-size: 12px`, `tabular-nums`.

### 5.10. Menus, `CommandPalette`, Overlays (`Dialog`, `Drawer`, `Window`, `Popover`, `Tooltip`)
- **`.sopro-menu` & `.sopro-popover`:** `border: 1px solid var(--sopro-border)`, `border-radius: 4px`, `background: var(--sopro-surface)`, `box-shadow: var(--sopro-shadow-md)`. `.sopro-menu-item` com `height: 32px`, `border-radius: 2px`, hover `--sopro-surface-hover`, `--danger` em `var(--sopro-danger-fg)`.
- **`.sopro-dialog` & `.sopro-palette`:** `border: 1px solid var(--sopro-border)`, `border-radius: var(--sopro-radius-lg)` (`6px`), `background: var(--sopro-surface)`, `box-shadow: var(--sopro-shadow-lg)`. No `CommandPalette`, `.sopro-palette-input` com `height: 40px; background: var(--sopro-subtle)` e `.sopro-palette-option[aria-selected="true"]` com `background: var(--sopro-primary-subtle); color: var(--sopro-primary-text); box-shadow: inset 2px 0 0 var(--sopro-primary-text)`.
- **`.sopro-tooltip`:** `padding: 4px 8px`, `border-radius: var(--sopro-radius-sm)` (`2px`), `font-size: 12px`. Em Light Mode: `background: #1f2328; color: #ffffff`. Em Dark Mode: `background: var(--sopro-surface-muted); border: 1px solid var(--sopro-border-strong); color: var(--sopro-foreground)`.

### 5.11. Feedback (`Alert`, `Toast`, `Progress`, `Spinner`, `Skeleton`), `FileUpload`, `SplitPane` & `ColorPicker`
- **`.sopro-alert`:** `padding: 8px 12px`, `border: 1px solid var(--_alert-border)`, **`border-inline-start: 3px solid var(--_alert-fg)`**, `border-radius: 4px`, `background: var(--_alert-bg)`, `box-shadow: none` (mapeado para os pares `-subtle` / `-border` / `-fg` de cada variante).
- **`.sopro-toast`:** `padding: 8px 10px 8px 12px`, `border: 1px solid var(--sopro-border)`, `border-inline-start: 3px solid var(--c)`, `border-radius: 4px`, `background: var(--sopro-surface)`, `box-shadow: var(--sopro-shadow-md)`.
- **`.sopro-progress`:** `height: 6px`, **`border-radius: var(--sopro-radius-sm)` (`2px`)** (substituindo `999px`), `background: var(--sopro-subtle)`, barra `.sopro-progress-bar` em `var(--sopro-primary)`.
- **`.sopro-skeleton`:** `border-radius: var(--sopro-radius-sm)` (`2px`), `background: var(--sopro-subtle)`.
- **`.sopro-upload-zone`:** `border: 1px dashed var(--sopro-border-strong)`, `border-radius: 4px`, `background: var(--sopro-subtle)`; hover/dragover com `border-color: var(--sopro-primary-text); background: var(--sopro-primary-subtle)`.
- **`.sopro-split-bar`:** linha central de `1px` em `--sopro-border`, expandindo para `3px` em `--sopro-primary` no hover/drag.
- **`.sopro-color-swatch` & `.sopro-color-hue`:** swatches quadrados técnicos (`border-radius: 2px`–`4px`) em vez de círculos `50%`.

### 5.12. Admin Kit (`ui/admin/styles/admin.css`)
- **`.sopro-sidebar`:** `--w: var(--sopro-sidebar-width, 240px)`, `background: var(--sopro-surface)`, `border-inline-end: 1px solid var(--sopro-border)`, `box-shadow: none` no desktop (`--sopro-shadow-lg` apenas no drawer mobile `< 768px` e submenus flutuantes da rail colapsada).
- **`.sopro-appbar`:** `min-height: var(--sopro-appbar-height)` (`48px`), `padding: 0 16px`, `background: var(--sopro-surface)`, `border-block-end: 1px solid var(--sopro-border)`, `box-shadow: none`.
- **`.sopro-content`:** `--pd: calc(20px * var(--sopro-density)) calc(24px * var(--sopro-density))`.
- **`.sopro-nav-item`:** `height: var(--sopro-control-height)` (`32px`), `padding: 0 10px`, `border-radius: 4px`, `gap: 8px`. Hover: `background: var(--sopro-surface-hover)`. Estado ativo (`.sopro-nav-item.is-active`):
  ```css
  .sopro-nav-item.is-active {
    background: var(--sopro-primary-subtle);
    color: var(--sopro-primary-text);
    font-weight: var(--sopro-font-weight-bold);
    box-shadow: inset 2px 0 0 var(--sopro-primary-text);
  }
  ```
- **`.sopro-page-title`:** `font-size: var(--sopro-text-lg)` (`18px`), `font-weight: 600`, `line-height: 1.33`.
- **`.sopro-bell-count`:** `border-radius: 2px`–`4px` (alinhado ao novo `.sopro-badge`).

---

## 6. Estrutura do Arquivo FigCraft (`sopro-ui-design-system.figcraft`)

O arquivo `docs/design-system/sopro-ui-design-system.figcraft` contém:
- **Variable Collections Nativas:**
  - `Sopro Colors` (38 variáveis semânticas com modos `Light` e `Dark` e `codeSyntax.WEB` mapeado para `var(--sopro-*)`).
  - `Sopro Metrics` (20 variáveis de raios, alturas e espaçamentos).
- **5 Páginas Completas (Light Mode e Dark Mode lado a lado em `1440px`):**
  1. `01 · Foundations & Tokens`: Superfícies, bordas `1px`, textos, primária corporativa, paleta semântica, escala tipográfica (`Inter` + `Menlo` tabular), raios (`0/2/4/6px`), alturas (`28/32/34/48px`) e grid de `4px`.
  2. `02 · Core Components`: Componentes mestres reutilizáveis (Assets) + matrizes completas de `Button`, `Input / Select / Textarea / Form Field / Checkbox / Switch`, `Badge / Status`, `Card` (operacional e KPI flat) e `DataGrid` enxuto com paginação.
  3. `03 · Pickers, Tree, Accordion & Tabs`: `DatePicker`, `Range Calendar` com presets, `TimePicker`, `Multi-Select Combobox` com chips `2px`, `InputGroup`, `Accordion`, `Tree` (Plano de Contas ERP), `Tabs`, `Workspace Tabs` e `Stepper`.
  4. `04 · Overlays, Feedback & Upload`: `MenuBar`, `Dropdown`, `Command Palette`, `Dialog` de confirmação, `Tooltip`, `Alert` (3px left accent), `Toast`, `Progress`, `Skeleton`, `FileUpload`, `DataGrid Grouping & Inline Row Edit`, `SplitPane` e `ColorPicker`.
  5. `05 · Sample Screen (ERP)`: Tela realista de gestão comercial/fiscal B2B integrando `Sidebar` (`240px`) + `Topbar` (`48px`) + 4 KPIs flat + Formulário de homologação cadastral + `DataGrid` completo.
