<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Paquetes

Un paquete reúne destinos, sus plantillas, paquetes de reglas, conjuntos con nombre y paletas en un directorio, para
compartirlos y versionarlos juntos. relmu encuentra cada directorio que contiene un `pack.yaml` en
`$XDG_CONFIG_HOME/relmu/packs/`, `$XDG_DATA_HOME/relmu/packs/` y `.relmu/packs/` del proyecto, el más cercano entre el
directorio actual y sus superiores que contiene `.relmu/`; un nombre de paquete que aparece en dos lugares es un error
que nombra ambos. El contenido está en subdirectorios fijos:

- `targets/` (destinos declarados y sus plantillas) y `rules/` (paquetes de reglas) se suman a `build` y `convert` junto
  a `--targets` y `--rules`. Los destinos de todos los directorios forman un solo conjunto, así que `extends` alcanza un
  destino propio o de otro paquete; un destino o paquete de reglas declarado dos veces es un error que nombra ambos
  archivos.
- `palettes/<name>.yaml` se construye como `relmu build pack:<pack>/<name>`, y `pack:<pack>/<name>` sirve como `path` de
  paleta en la configuración del host.
- `names/` solo se cuenta, hasta que relmu lea los conjuntos con nombre.

`relmu packs --check` carga cada destino, paquete de reglas y paleta, y sale con 2 en el primero roto.
`RELMU_NO_PACKS=1` desactiva los paquetes. El esquema es `schema/pack-v1.json`.

```yaml
# ~/.local/share/relmu/packs/kitty-extras/pack.yaml
schema: 1
name: kitty-extras
version: 1.0.0
licence: MIT
homepage: https://example.org/kitty-extras
```

```console
$ relmu packs
kitty-extras 1.0.0 (MIT)  targets 1, rules 0, names 0, palettes 1
  /home/me/.local/share/relmu/packs/kitty-extras
```
