# Herramientas de automatización

## Gestor de dependencias

**Elegido: `go mod`.** Es el gestor de dependencias oficial de Go y es el
  estándar del lenguaje desde Go 1.16. Otras herramientas anteriores como `dep`, `glide`,
  `godep` quedaron obsoletas.

## Gestor de tareas

Las herramientas que he comparado son `xc`, `rex`, `1build` y `grog`. Finalmente `make` al estar ya instalado en mi entorno de medición.

### Entorno de las mediciones
Las mediciones se han hecho en Ubuntu 22.04.5 LTS, con hyperfine 2.0.0 y go 1.27.5.

![Entorno](../imagenes/entorno.png)

### Tiempos de instalación de cada gestor

Los tiempos se han mediod con hyperfine para poder tomar una media de varias ejecuciones, en mi caso 3. xc y rex se instalan con `go install` y 1build y grog con el binario de su repositorio correspondiente.

| Herramienta | Media | σ | Mín – Máx |
|---|---|---|---|
| xc v0.9.9 | 9.604 s | 0.376 s | 9.213 – 9.963 s |
| rex v0.5.0 | 5.559 s | 1.667 s | 4.448 – 7.475 s |
| 1build v1.10.4 | 1.034 s | 0.297 s | 0.770 – 1.355 s |
| grog v0.50.0 | 16.885 s | 3.442 s | 13.059 – 19.729 s |

![Medición de instalación](../imagenes/instalacion.png)

`make` no aparece en esta tabla porque ya está instalado en el entorno de medición y no
lo instalé de forma manual: apt-mark showmanual no lo lista y no consta en el historial de apt.

![make ya instalado](../imagenes/make_instalado.png)


### Tiempos de ejecución de `check`

De nuevo tomadas con hyperfine, esta vez con 200 ejecuciones de la tarea `check` en cada
herramienta. Todas realizan la misma orden: gofmt -e internal/ > /dev/null

| Herramienta | Media | σ | Mín – Máx |
|---|---|---|---|
| make | 3.2 ms | 0.4 ms | 2.6 – 5.0 ms |
| rex | 3.2 ms | 0.2 ms | 2.8 – 4.5 ms |
| 1build | 4.0 ms | 0.6 ms | 3.4 – 9.3 ms |
| xc | 228.2 ms | 6.2 ms | 219.6 – 264.9 ms |
| grog | 519.7 ms | 2.7 ms | 516.5 – 536.0 ms |

![Medición de ejecución](../imagenes/ejecucion.png)

## Decisión

Utilizando como criterios los tiempos de ejecución e instalación que he medido con anterioridad, primero descarto grog y xc debido al elevado tiempo de ejecución respecto al resto de herramientas. Me quedarían make, rex y 1build. Todos con unos tiempos de ejecución muy similares, sin embargo make y rex son un poco más rápidos que 1build. Entre make y rex la diferencia es tan pequeña que no se puede decidir por tiempo de ejecución. Por ello voy a usar el tiempo de instalación como criterio definitivo, donde gana `make` al venir preinstalado en el entorno que he utilizado para las mediciones.

Por lo tanto, decisión final: `make`
