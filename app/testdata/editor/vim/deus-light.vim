" Deus Light, written by relmu: `:colorscheme deus-light`.
hi clear
if exists('syntax_on')
  syntax reset
endif
set background=light
let g:colors_name = 'deus-light'
hi Normal guifg=#584624 ctermfg=238 guibg=#faf8f4 ctermbg=231 gui=NONE cterm=NONE
hi NormalFloat guifg=#584624 ctermfg=238 guibg=#f0ecde ctermbg=255 gui=NONE cterm=NONE
hi FloatBorder guifg=#e7d2ac ctermfg=187 guibg=#f0ecde ctermbg=255 gui=NONE cterm=NONE
hi Cursor guifg=#faf8f4 ctermfg=231 guibg=#231d11 ctermbg=234 gui=NONE cterm=NONE
hi CursorLine guibg=#f7f5ee ctermbg=255 gui=NONE cterm=NONE
hi CursorColumn guibg=#f7f5ee ctermbg=255 gui=NONE cterm=NONE
hi ColorColumn guibg=#f7f5ee ctermbg=255 gui=NONE cterm=NONE
hi CursorLineNr guifg=#7a5c21 ctermfg=94 guibg=#f7f5ee ctermbg=255 gui=NONE cterm=NONE
hi LineNr guifg=#9b8558 ctermfg=101 gui=NONE cterm=NONE
hi SignColumn guibg=#faf8f4 ctermbg=231 gui=NONE cterm=NONE
hi FoldColumn guifg=#9b8558 ctermfg=101 guibg=#faf8f4 ctermbg=231 gui=NONE cterm=NONE
hi Folded guifg=#7a5c21 ctermfg=94 guibg=#f6f3ea ctermbg=255 gui=NONE cterm=NONE
hi VertSplit guifg=#e7d2ac ctermfg=187 gui=NONE cterm=NONE
hi WinSeparator guifg=#e7d2ac ctermfg=187 gui=NONE cterm=NONE
hi StatusLine guifg=#584624 ctermfg=238 guibg=#f6f3ea ctermbg=255 gui=NONE cterm=NONE
hi StatusLineNC guifg=#7a5c21 ctermfg=94 guibg=#f6f3ea ctermbg=255 gui=NONE cterm=NONE
hi TabLine guifg=#7a5c21 ctermfg=94 guibg=#f6f3ea ctermbg=255 gui=NONE cterm=NONE
hi TabLineFill guibg=#f6f3ea ctermbg=255 gui=NONE cterm=NONE
hi TabLineSel guifg=#231d11 ctermfg=234 guibg=#faf8f4 ctermbg=231 gui=NONE cterm=NONE
hi Pmenu guifg=#584624 ctermfg=238 guibg=#f0ecde ctermbg=255 gui=NONE cterm=NONE
hi PmenuSel guifg=#231d11 ctermfg=234 guibg=#e7d2ac ctermbg=187 gui=NONE cterm=NONE
hi PmenuSbar guibg=#f0ecde ctermbg=255 gui=NONE cterm=NONE
hi PmenuThumb guibg=#e7d2ac ctermbg=187 gui=NONE cterm=NONE
hi Visual guibg=#e7d2ac ctermbg=187 gui=NONE cterm=NONE
hi Search guifg=#584624 ctermfg=238 guibg=#d4c9b4 ctermbg=251 gui=NONE cterm=NONE
hi IncSearch guifg=#faf8f4 ctermfg=231 guibg=#7a5c21 ctermbg=94 gui=NONE cterm=NONE
hi CurSearch guifg=#faf8f4 ctermfg=231 guibg=#231d11 ctermbg=234 gui=NONE cterm=NONE
hi MatchParen guifg=#231d11 ctermfg=234 guibg=#f0ecde ctermbg=255 gui=NONE cterm=NONE
hi NonText guifg=#9b8558 ctermfg=101 gui=NONE cterm=NONE
hi SpecialKey guifg=#9b8558 ctermfg=101 gui=NONE cterm=NONE
hi Whitespace guifg=#e7d2ac ctermfg=187 gui=NONE cterm=NONE
hi Directory guifg=#4874a0 ctermfg=31 gui=NONE cterm=NONE
hi Title guifg=#231d11 ctermfg=234 gui=NONE cterm=NONE
hi ErrorMsg guifg=#da2424 ctermfg=160 gui=NONE cterm=NONE
hi WarningMsg guifg=#8e6b00 ctermfg=94 gui=NONE cterm=NONE
hi MoreMsg guifg=#008238 ctermfg=28 gui=NONE cterm=NONE
hi Question guifg=#008238 ctermfg=28 gui=NONE cterm=NONE
hi ModeMsg guifg=#231d11 ctermfg=234 gui=NONE cterm=NONE
hi DiffAdd guibg=#e3eee3 ctermbg=255 gui=NONE cterm=NONE
hi DiffDelete guibg=#f7e5e1 ctermbg=255 gui=NONE cterm=NONE
hi DiffChange guibg=#f0ecde ctermbg=255 gui=NONE cterm=NONE
hi DiffText guibg=#d4c9b4 ctermbg=251 gui=NONE cterm=NONE
hi diffAdded guifg=#007b35 ctermfg=28 gui=NONE cterm=NONE
hi diffRemoved guifg=#d1141b ctermfg=160 gui=NONE cterm=NONE
hi DiagnosticError guifg=#da2424 ctermfg=160 gui=NONE cterm=NONE
hi DiagnosticWarn guifg=#8e6b00 ctermfg=94 gui=NONE cterm=NONE
hi DiagnosticInfo guifg=#4874a0 ctermfg=31 gui=NONE cterm=NONE
hi DiagnosticHint guifg=#7a5c21 ctermfg=94 gui=NONE cterm=NONE
hi DiagnosticOk guifg=#008238 ctermfg=28 gui=NONE cterm=NONE
hi Comment guifg=#836e42 ctermfg=94 gui=italic cterm=italic
hi SpecialComment guifg=#836e42 ctermfg=94 gui=italic cterm=italic
hi Constant guifg=#9a5a95 ctermfg=96 gui=italic cterm=italic
hi String guifg=#487c53 ctermfg=29 gui=NONE cterm=NONE
hi Character guifg=#487c53 ctermfg=29 gui=NONE cterm=NONE
hi Number guifg=#90618b ctermfg=96 gui=NONE cterm=NONE
hi Float guifg=#90618b ctermfg=96 gui=NONE cterm=NONE
hi Boolean guifg=#9a5a95 ctermfg=96 gui=NONE cterm=NONE
hi Identifier guifg=#584624 ctermfg=238 gui=NONE cterm=NONE
hi Function guifg=#231d11 ctermfg=234 gui=NONE cterm=NONE
hi Statement guifg=#7a5c21 ctermfg=94 gui=bold cterm=bold
hi Conditional guifg=#7a5c21 ctermfg=94 gui=bold cterm=bold
hi Repeat guifg=#7a5c21 ctermfg=94 gui=bold cterm=bold
hi Exception guifg=#7a5c21 ctermfg=94 gui=bold cterm=bold
hi Keyword guifg=#7a5c21 ctermfg=94 gui=bold cterm=bold
hi Include guifg=#7a5c21 ctermfg=94 gui=bold cterm=bold
hi Label guifg=#7a5c21 ctermfg=94 gui=NONE cterm=NONE
hi Operator guifg=#7a5c21 ctermfg=94 gui=NONE cterm=NONE
hi PreProc guifg=#9e4941 ctermfg=95 gui=NONE cterm=NONE
hi Define guifg=#9e4941 ctermfg=95 gui=NONE cterm=NONE
hi Macro guifg=#9e4941 ctermfg=95 gui=NONE cterm=NONE
hi PreCondit guifg=#9e4941 ctermfg=95 gui=NONE cterm=NONE
hi Type guifg=#006e73 ctermfg=23 gui=NONE cterm=NONE
hi Structure guifg=#006e73 ctermfg=23 gui=NONE cterm=NONE
hi Typedef guifg=#006e73 ctermfg=23 gui=NONE cterm=NONE
hi StorageClass guifg=#7a5c21 ctermfg=94 gui=NONE cterm=NONE
hi Special guifg=#946900 ctermfg=94 gui=NONE cterm=NONE
hi SpecialChar guifg=#946900 ctermfg=94 gui=NONE cterm=NONE
hi Tag guifg=#7a5c21 ctermfg=94 gui=NONE cterm=NONE
hi Delimiter guifg=#7a5c21 ctermfg=94 gui=NONE cterm=NONE
hi Debug guifg=#8e6b00 ctermfg=94 gui=NONE cterm=NONE
hi Underlined guifg=#4874a0 ctermfg=31 gui=NONE cterm=NONE
hi Error guifg=#ac000e ctermfg=124 gui=NONE cterm=NONE
hi Todo guifg=#8e6b00 ctermfg=94 gui=NONE cterm=NONE
let g:terminal_ansi_colors = ['#0d0d0d', '#9f5f58', '#487c53', '#7a5c21', '#4874a0', '#90618b', '#1c7c81', '#f0ecde', '#9b8558', '#ae574e', '#317f47', '#946900', '#3474b1', '#9a5a95', '#007d82', '#faf8f4']
