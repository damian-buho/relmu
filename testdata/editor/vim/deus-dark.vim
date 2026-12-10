" Deus Dark, written by relmu: `:colorscheme deus-dark`.
hi clear
if exists('syntax_on')
  syntax reset
endif
set background=dark
let g:colors_name = 'deus-dark'
hi Normal guifg=#e4cda2 ctermfg=187 guibg=#0d0d0d ctermbg=233 gui=NONE cterm=NONE
hi NormalFloat guifg=#e4cda2 ctermfg=187 guibg=#241d10 ctermbg=234 gui=NONE cterm=NONE
hi FloatBorder guifg=#403014 ctermfg=236 guibg=#241d10 ctermbg=234 gui=NONE cterm=NONE
hi Cursor guifg=#0d0d0d ctermfg=233 guibg=#d9cca4 ctermbg=187 gui=NONE cterm=NONE
hi CursorLine guibg=#16130e ctermbg=233 gui=NONE cterm=NONE
hi CursorColumn guibg=#16130e ctermbg=233 gui=NONE cterm=NONE
hi ColorColumn guibg=#16130e ctermbg=233 gui=NONE cterm=NONE
hi CursorLineNr guifg=#daab57 ctermfg=179 guibg=#16130e ctermbg=233 gui=NONE cterm=NONE
hi LineNr guifg=#b29258 ctermfg=137 gui=NONE cterm=NONE
hi SignColumn guibg=#0d0d0d ctermbg=233 gui=NONE cterm=NONE
hi FoldColumn guifg=#b29258 ctermfg=137 guibg=#0d0d0d ctermbg=233 gui=NONE cterm=NONE
hi Folded guifg=#daab57 ctermfg=179 guibg=#1a160f ctermbg=233 gui=NONE cterm=NONE
hi VertSplit guifg=#403014 ctermfg=236 gui=NONE cterm=NONE
hi WinSeparator guifg=#403014 ctermfg=236 gui=NONE cterm=NONE
hi StatusLine guifg=#e4cda2 ctermfg=187 guibg=#1a160f ctermbg=233 gui=NONE cterm=NONE
hi StatusLineNC guifg=#daab57 ctermfg=179 guibg=#1a160f ctermbg=233 gui=NONE cterm=NONE
hi TabLine guifg=#daab57 ctermfg=179 guibg=#1a160f ctermbg=233 gui=NONE cterm=NONE
hi TabLineFill guibg=#1a160f ctermbg=233 gui=NONE cterm=NONE
hi TabLineSel guifg=#d9cca4 ctermfg=187 guibg=#0d0d0d ctermbg=233 gui=NONE cterm=NONE
hi Pmenu guifg=#e4cda2 ctermfg=187 guibg=#241d10 ctermbg=234 gui=NONE cterm=NONE
hi PmenuSel guifg=#d9cca4 ctermfg=187 guibg=#3e3116 ctermbg=236 gui=NONE cterm=NONE
hi PmenuSbar guibg=#241d10 ctermbg=234 gui=NONE cterm=NONE
hi PmenuThumb guibg=#403014 ctermbg=236 gui=NONE cterm=NONE
hi Visual guibg=#3e3116 ctermbg=236 gui=NONE cterm=NONE
hi Search guifg=#e4cda2 ctermfg=187 guibg=#4a3c23 ctermbg=237 gui=NONE cterm=NONE
hi IncSearch guifg=#0d0d0d ctermfg=233 guibg=#daab57 ctermbg=179 gui=NONE cterm=NONE
hi CurSearch guifg=#0d0d0d ctermfg=233 guibg=#d9cca4 ctermbg=187 gui=NONE cterm=NONE
hi MatchParen guifg=#d9cca4 ctermfg=187 guibg=#241d10 ctermbg=234 gui=NONE cterm=NONE
hi NonText guifg=#b29258 ctermfg=137 gui=NONE cterm=NONE
hi SpecialKey guifg=#b29258 ctermfg=137 gui=NONE cterm=NONE
hi Whitespace guifg=#403014 ctermfg=236 gui=NONE cterm=NONE
hi Directory guifg=#77b7f9 ctermfg=111 gui=NONE cterm=NONE
hi Title guifg=#d9cca4 ctermfg=187 gui=NONE cterm=NONE
hi ErrorMsg guifg=#ff9488 ctermfg=210 gui=NONE cterm=NONE
hi WarningMsg guifg=#eab308 ctermfg=178 gui=NONE cterm=NONE
hi MoreMsg guifg=#2ccb63 ctermfg=41 gui=NONE cterm=NONE
hi Question guifg=#2ccb63 ctermfg=41 gui=NONE cterm=NONE
hi ModeMsg guifg=#d9cca4 ctermfg=187 gui=NONE cterm=NONE
hi DiffAdd guibg=#161d18 ctermbg=234 gui=NONE cterm=NONE
hi DiffDelete guibg=#221a19 ctermbg=234 gui=NONE cterm=NONE
hi DiffChange guibg=#241d10 ctermbg=234 gui=NONE cterm=NONE
hi DiffText guibg=#4a3c23 ctermbg=237 gui=NONE cterm=NONE
hi diffAdded guifg=#77c488 ctermfg=78 gui=NONE cterm=NONE
hi diffRemoved guifg=#fa9b90 ctermfg=210 gui=NONE cterm=NONE
hi DiagnosticError guifg=#ff9488 ctermfg=210 gui=NONE cterm=NONE
hi DiagnosticWarn guifg=#eab308 ctermfg=178 gui=NONE cterm=NONE
hi DiagnosticInfo guifg=#77b7f9 ctermfg=111 gui=NONE cterm=NONE
hi DiagnosticHint guifg=#daab57 ctermfg=179 gui=NONE cterm=NONE
hi DiagnosticOk guifg=#2ccb63 ctermfg=41 gui=NONE cterm=NONE
hi Comment guifg=#cfae74 ctermfg=179 gui=italic cterm=italic
hi SpecialComment guifg=#cfae74 ctermfg=179 gui=italic cterm=italic
hi Constant guifg=#debcda ctermfg=182 gui=italic cterm=italic
hi String guifg=#76c387 ctermfg=78 gui=NONE cterm=NONE
hi Character guifg=#76c387 ctermfg=78 gui=NONE cterm=NONE
hi Number guifg=#e19bda ctermfg=182 gui=NONE cterm=NONE
hi Float guifg=#e19bda ctermfg=182 gui=NONE cterm=NONE
hi Boolean guifg=#debcda ctermfg=182 gui=NONE cterm=NONE
hi Identifier guifg=#e4cda2 ctermfg=187 gui=NONE cterm=NONE
hi Function guifg=#d9cca4 ctermfg=187 gui=NONE cterm=NONE
hi Statement guifg=#e3b460 ctermfg=179 gui=bold cterm=bold
hi Conditional guifg=#e3b460 ctermfg=179 gui=bold cterm=bold
hi Repeat guifg=#e3b460 ctermfg=179 gui=bold cterm=bold
hi Exception guifg=#e3b460 ctermfg=179 gui=bold cterm=bold
hi Keyword guifg=#e3b460 ctermfg=179 gui=bold cterm=bold
hi Include guifg=#e3b460 ctermfg=179 gui=bold cterm=bold
hi Label guifg=#e3b460 ctermfg=179 gui=NONE cterm=NONE
hi Operator guifg=#e3b460 ctermfg=179 gui=NONE cterm=NONE
hi PreProc guifg=#eabbb5 ctermfg=217 gui=NONE cterm=NONE
hi Define guifg=#eabbb5 ctermfg=217 gui=NONE cterm=NONE
hi Macro guifg=#eabbb5 ctermfg=217 gui=NONE cterm=NONE
hi PreCondit guifg=#eabbb5 ctermfg=217 gui=NONE cterm=NONE
hi Type guifg=#42cdd4 ctermfg=44 gui=NONE cterm=NONE
hi Structure guifg=#42cdd4 ctermfg=44 gui=NONE cterm=NONE
hi Typedef guifg=#42cdd4 ctermfg=44 gui=NONE cterm=NONE
hi StorageClass guifg=#e3b460 ctermfg=179 gui=NONE cterm=NONE
hi Special guifg=#d9cca4 ctermfg=187 gui=NONE cterm=NONE
hi SpecialChar guifg=#d9cca4 ctermfg=187 gui=NONE cterm=NONE
hi Tag guifg=#e3b460 ctermfg=179 gui=NONE cterm=NONE
hi Delimiter guifg=#daab57 ctermfg=179 gui=NONE cterm=NONE
hi Debug guifg=#eab308 ctermfg=178 gui=NONE cterm=NONE
hi Underlined guifg=#77b7f9 ctermfg=111 gui=NONE cterm=NONE
hi Error guifg=#ffbcb3 ctermfg=217 gui=NONE cterm=NONE
hi Todo guifg=#eab308 ctermfg=178 gui=NONE cterm=NONE
let g:terminal_ansi_colors = ['#241d10', '#f8998e', '#76c387', '#daab57', '#77b7f9', '#e19bda', '#36c4cb', '#e4cda2', '#b29258', '#eabbb5', '#b0d3b6', '#d9cca4', '#aeccec', '#debcda', '#9ed4d7', '#eee9d9']
