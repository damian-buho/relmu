<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Кольори, які читає relmu

relmu перетворює, змішує, масштабує та перевіряє контраст кольорів у командному рядку й у вигляді пакетів Go.

Кожна команда приймає будь-який колір CSS: hex (`#eab308`, `#f00`, `#eab30880`), назву CSS (`gold`, `rebeccapurple`,
`transparent`), `rgb()`, `hsl()`, `oklch()` або `oklab()`, з `/ alpha` або без нього. Беріть у лапки колір, що містить
`#`, пробіли чи дужки, щоб оболонка передала його цілим: `relmu color 'oklch(70% 0.3 150)'`.

relmu записує колір як `oklch(L% C H)`, округлений до двох знаків для L і H та до чотирьох для C.
