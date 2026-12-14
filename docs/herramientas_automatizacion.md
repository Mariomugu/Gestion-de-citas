# Herramientas de automatización

## Gestor de dependencias

**Elegido: `go mod`.** Es el gestor de dependencias oficial de Go y es el estándar del lenguaje desde Go 1.16.

## Gestor de tareas

Las herramientas que se van a comparar son `xc`, `rex`, `1build`, `grog` y `make`. [Alternativas a make](https://awesomego.dev/build-automation)

Los criterios que se utilizarán para tomar la decisión sobre que gestor de tareas utilizar son el tiempo de instalación y el tiempo de ejecución de la tarea check.

### Entorno de las mediciones
Las mediciones se han hecho en Ubuntu 22.04.5 LTS, con hyperfine 2.0.0 y go 1.27.5. Se indican el entorno y las versiones porque los tiempos pueden variar según el sistema y las versiones utilizadas.

![Entorno](../imagenes/entorno.png)

### Tiempos de instalación de cada gestor

Los tiempos se han mediod con hyperfine para poder tomar una media de varias ejecuciones, en mi caso 3. xc y rex se instalan con `go install` y 1build y grog con el binario de su repositorio correspondiente.

Tiempo que tarda de media cada herramienta tras 3 instalaciones:

- `xc` v0.9.9 tarda 9.604 s
- `rex` v0.5.0 tarda 5.559 s
- `1build` v1.10.4 tarda 1.034 s
- `grog` v0.50.0 tarda 16.885 s

![Medición de instalación](../imagenes/instalacion.png)

`make` no se compara porque ya está instalado en el entorno de medición y no
lo instalé de forma manual: apt-mark showmanual no lo lista y no consta en el historial de apt.

![make ya instalado](../imagenes/make_instalado.png)


### Tiempos de ejecución de `check`

De nuevo tomadas con hyperfine, esta vez con 200 ejecuciones de la tarea `check` en cada
herramienta. Todas realizan la misma orden: gofmt -e internal/ > /dev/null

Tiempo que tarda de media cada herramienta tras 200 ejecuciones:

- `make` tarda 3.2 ms
- `rex` tarda 3.2 ms
- `1build` tarda 4.0 ms
- `xc` tarda 228.2 ms
- `grog` tarda 519.7 ms

![Medición de ejecución](../imagenes/ejecucion.png)

## Decisión

Utilizando como criterios los tiempos de ejecución e instalación que he medido con anterioridad, primero descarto grog y xc debido al elevado tiempo de ejecución respecto al resto de herramientas. Me quedarían make, rex y 1build. Todos con unos tiempos de ejecución muy similares, sin embargo make y rex son un poco más rápidos que 1build. Entre make y rex la diferencia es tan pequeña que no se puede decidir por tiempo de ejecución. Por ello voy a usar el tiempo de instalación como criterio definitivo, donde gana `make` al venir preinstalado en el entorno que he utilizado para las mediciones.

Por lo tanto, decisión final: `make`
