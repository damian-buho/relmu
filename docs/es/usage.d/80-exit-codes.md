<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Códigos de salida

| Código | Significado | Solución |
|---|---|---|
| 0 | correcto | — |
| 1 | error inesperado | infórmalo junto con el comando que ejecutaste |
| 2 | uso incorrecto | ejecuta el comando con `--help` |
| 3 | no se pudo leer un color | el mensaje indica la posición; escribe el color como hex, un nombre CSS o una función CSS |
| 4 | el par está por debajo de `--tier`, ninguna luminosidad alcanza un `--ratio`, `build` dejó una etiqueta o un par por debajo de su nivel, o un exportador de `convert` rechazó un color | elige otro color, o un nivel o ratio más bajo; lee las filas `NO` del informe |
| 5 | `check-updates` no pudo acceder a kiota.ch tras 3 intentos | revisa la red, aumenta `--timeout` |
