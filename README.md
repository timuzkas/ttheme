# ttheme

keeps your terminal apps looking consistent without the headache

ttheme is a simple colorscheme manager with templates to apply them across your apps.

## how it works

you keep your colors in `~/.config/ttheme/palette.toml`. the template files are just your existing app configs with `{{.bg}}` or `{{.accent}}` wherever you'd normally put a hex code. when you run `ttheme apply`, it fills in the blanks and writes the results where they need to go.

## install

```
go install github.com/timuzkas/ttheme@latest
```

or clone and `go build`

## usage

```
ttheme apply              # render all templates
ttheme apply alacritty    # just one app
ttheme set accent #ff6600 # change a color and apply
ttheme status             # see your current palette
ttheme list               # show configured apps
ttheme diff               # preview changes without writing
```

## config location

by default it looks for `~/.config/ttheme/palette.toml`. you can point it elsewhere with `--config` if you want.

that's pretty much it. copy a template, add some `{{.colorname}}` placeholders, add the app to your palette.toml, and you're good.
