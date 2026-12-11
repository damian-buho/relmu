<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Colores que lee relmu

relmu convierte, mezcla, escala y comprueba el contraste de colores, en la línea de comandos y como paquetes de Go.

Todos los comandos aceptan cualquier color CSS: hex (`#eab308`, `#f00`, `#eab30880`), un nombre CSS (`gold`,
`rebeccapurple`, `transparent`), `rgb()`, `hsl()`, `oklch()` u `oklab()`, con o sin `/ alpha`. Entrecomilla un color que
contenga `#`, espacios o paréntesis para que el shell lo pase entero: `relmu color 'oklch(70% 0.3 150)'`.

relmu escribe un color como `oklch(L% C H)`, redondeado a dos decimales para L y H y a cuatro para C.
