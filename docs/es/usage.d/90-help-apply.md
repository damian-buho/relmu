<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu apply

```console
$ relmu apply --help
Construye cada paleta de la configuración del host y escribe todos sus destinos.

apply construye cada paleta que la configuración del host ($XDG_CONFIG_HOME/relmu/config.yaml) lista con destinos, renderiza cada destino y luego los escribe todos. No se escribe nada cuando alguna paleta tiene texto por debajo de su nivel, cuando dos destinos escribirían el mismo archivo o la misma región de marcadores, o cuando se reemplazaría sin --force un archivo que relmu no escribió.

Después de escribir, apply ejecuta los hooks de cada destino cuyo archivo cambió, en el orden de la configuración. Un hook ve cada etiqueta de la variante del destino como RELMU_<TAG>_HEX y RELMU_<TAG>_R, _G y _B (0–255), además de RELMU_PALETTE, RELMU_VARIANT, RELMU_TARGET y RELMU_OUTPUT. Sale con 8 cuando un hook falla o supera --hook-timeout; los demás hooks se ejecutan igual.

Palabras usadas aquí:
  tag          Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  variant      Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  tier         El contraste mínimo que una etiqueta debe mantener en cada fondo en el que se apoya, como ratio WCAG y puntuación APCA.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: qué paleta va a qué archivo de cada aplicación en esta máquina.
  target       Un archivo de aplicación que relmu escribe desde una paleta, como un esquema de colores de Konsole o un tema de VS Code.
  hook         Un comando que la configuración del host ejecuta después de que relmu apply cambie el archivo de un destino, como uno que le dice a la aplicación que recargue su tema.
  rule pack    Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary   Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # tematiza cada aplicación que lista la configuración del host
  relmu apply
  # di qué archivos cambiarían y qué hooks se ejecutarían, sin escribir nada
  relmu apply --dry-run
  # reemplaza archivos de aplicaciones que relmu no escribió, sin preguntar
  relmu apply --force
  # escribe los archivos pero no ejecutes ningún hook
  relmu apply --no-hooks
  # da un minuto a cada hook lento
  relmu apply --hook-timeout 1m
  # con tus propios paquetes de reglas, destinos y vocabulario
  relmu apply --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Uso:
  relmu apply [flags]

Opciones:
  -n, --dry-run                renderiza los destinos y dice qué archivos cambiarían y qué hooks se ejecutarían, sin escribir
  -f, --force                  reemplaza los archivos de destino que relmu no escribió, sin preguntar
  -h, --help                   muestra esta ayuda
      --hook-timeout duration  detén un hook que siga ejecutándose tras esta duration (por defecto 30s)
      --no-hooks               escribe los destinos pero no ejecutes ninguno de sus hooks
      --rules directorio       directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --targets directorio     directorio de destinos declarados (por defecto $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary archivo     archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-apply

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
