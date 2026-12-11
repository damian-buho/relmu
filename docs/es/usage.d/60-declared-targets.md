<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Destinos declarados

Una aplicación para la que relmu no tiene formato no necesita código Go: un archivo de destino en
`$XDG_CONFIG_HOME/relmu/targets/` (o `--targets DIR` en `build` y `convert`) nombra los archivos que genera, y su
`name` sirve entonces como formato en los destinos de la configuración del equipo y en `convert --to`. La `template` de
cada artefacto está junto al archivo de destino; el sufijo `.mustache` selecciona Mustache, cualquier otro, Go
`text/template`. El nombre `file` también es una plantilla, así que un artefacto puede escribir un archivo por
variante; `kind: dark` o `light` lo limita a esas variantes. `extends` hereda los artefactos de otro destino, y un
artefacto con el mismo `file` reemplaza al heredado. El esquema es `schema/target-v1.json`.

```yaml
# ~/.config/relmu/targets/fuzzel.yaml
version: 1
name: fuzzel
artifacts:
  - {file: fuzzel.ini, template: fuzzel.ini.tmpl}
```

```text
[colors]
background={{.colors.bg.hex_no_hash}}ff
text={{tag "fg" | hex_no_hash}}ff
selection={{tag "accent" | darken 0.2 | hex_no_hash}}ff
```

Con `{name: fuzzel, palette: ember, variant: dark, format: fuzzel, output: ~/.config/fuzzel/ember.ini}` en la
configuración del equipo, `relmu build ember.yaml` escribe:

```text
[colors]
background=1b1b1fff
text=f7f3eaff
selection=bb5e30ff
```

Las plantillas ven `name`, `slug`, `description`, `author`, `variant`, `variant_slug`, `kind` y `colors`, con cada
etiqueta del vocabulario y sus filtros sin parámetros (`{{colors.bg.hex}}` en Mustache). Las plantillas de Go reciben
además `tag`, que elige cualquier etiqueta a través de su cadena de respaldo, y todos los filtros de color: `hex`,
`hex_no_hash`, `hex_upper`, `rgb`, `rgba ALPHA`, `rgb_float`, `oklch`, `ansi256`, `alpha P`, `lighten P`, `darken P`.
Una plantilla nunca lee otro archivo, y una variable que no se resuelve hace fallar el renderizado en ambos motores. El
nombre `relmu` está reservado para `convert --to relmu`.
