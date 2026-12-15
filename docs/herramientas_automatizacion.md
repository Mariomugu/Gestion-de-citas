# Herramientas de automatización

## Gestor de dependencias

**Elegido: `go mod`.** Es el gestor de dependencias oficial de Go y es el estándar del lenguaje desde Go 1.16.

## Gestor de tareas

Las herramientas que se van a comparar son `xc`, `rex`, `1build`, `grog` y `taskctl`. [Alternativas a make](https://awesomego.dev/build-automation)

Los criterios que se utilizarán para tomar la decisión sobre que gestor de tareas utilizar son el tiempo de instalación y el tiempo de ejecución de la tarea check.

### Entorno de las mediciones
Las mediciones se han hecho en Ubuntu 22.04.5 LTS, con hyperfine 2.0.0 y go 1.27.5. Se indican el entorno y las versiones porque los tiempos pueden variar según el sistema y las versiones utilizadas.

![Entorno](../imagenes/entorno.png)

### Tiempos de instalación de cada gestor

Los tiempos se han medido con hyperfine para poder tomar una media de varias ejecuciones, en este caso 5. Todas se han instalado de la misma forma, mediante el binario de su repositorio correspondiente, para que los tiempos sean comparables.

Tiempo que tarda de media cada herramienta tras 5 instalaciones:

- `xc` v0.9.9 tarda 1.48 s
- `rex` v0.5.0 tarda 539.4 ms
- `1build` v1.10.4 tarda 1.093 s
- `grog` v0.50.0 tarda 19.433 s
- `taskctl` v1.4.2 tarda 1.351 s

![Medición de instalación](../imagenes/instalacion.png)

### Tiempos de ejecución de `check`

De nuevo tomadas con hyperfine, esta vez con 200 ejecuciones de la tarea `check` en cada herramienta. Todas realizan la misma orden: gofmt -e internal/ > /dev/null

Tiempo que tarda de media cada herramienta tras 200 ejecuciones:

- `rex` tarda 2.9 ms
- `1build` tarda 3.5 ms
- `xc` tarda 225.8 ms
- `grog` tarda 518.5 ms
- `taskctl` tarda 3.7 ms

![Medición de ejecución](../imagenes/ejecucion.png)

## Decisión

Utilizando como criterios los tiempos de ejecución e instalación que he medido con anterioridad, primero descarto grog y xc debido a que tardan más de 60 veces lo que tardan las demás herramientas. Me quedarían taskctl, rex y 1build, las tres con unos tiempos de ejecución muy similares, ni 1 ms de diferencia. Como la diferencia es tan pequeña, no se puede decidir por tiempo de ejecución. Por ello voy a usar ahora el tiempo de instalación, aquí tanto taskctl como 1build tardan más de 1s mientras que `rex` con sus 539 ms tarda menos de de la mitad de tiempo que las otras dos opciones y siendo por tanto la mejor.

Por lo tanto, decisión final: `rex`
