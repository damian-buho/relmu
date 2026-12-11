<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu apply

```console
$ relmu apply --help
Build every palette of the host config and write all its targets.

apply builds each palette the host config ($XDG_CONFIG_HOME/relmu/config.yaml) lists with targets, renders every target, then writes them all. Nothing is written when any palette has text below its tier, when two targets would write the same file or the same marker region, or when a file relmu did not write would be replaced without --force.

After writing, apply runs the hooks of each target whose file changed, in config order. A hook sees every tag of the target’s variant as RELMU_<TAG>_HEX and RELMU_<TAG>_R, _G and _B (0–255), plus RELMU_PALETTE, RELMU_VARIANT, RELMU_TARGET and RELMU_OUTPUT. Exits 8 when a hook fails or runs past --hook-timeout; the other hooks still run.

Words used here:
  tag          A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant      One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  tier         The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target       An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  hook         A command the host config runs after relmu apply changed a target’s file, such as one that tells the app to reload its theme.
  rule pack    A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary   Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # theme every app the host config lists
  relmu apply
  # say which files would change and which hooks would run, write nothing
  relmu apply --dry-run
  # replace app files relmu did not write, without asking
  relmu apply --force
  # write the files but run no hook
  relmu apply --no-hooks
  # give slow hooks a minute each
  relmu apply --hook-timeout 1m
  # with your own rule packs, targets and vocabulary
  relmu apply --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Uso:
  relmu apply [flags]

Opciones:
  -n, --dry-run                render the targets and say which files would change and which hooks would run, without writing
  -f, --force                  reemplaza los archivos de destino que relmu no escribió, sin preguntar
  -h, --help                   muestra esta ayuda
      --hook-timeout duration  stop a hook still running after this duration (por defecto 30s)
      --no-hooks               write the targets but run none of their hooks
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
