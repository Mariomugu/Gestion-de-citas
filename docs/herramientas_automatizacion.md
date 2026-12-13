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

De nuevo tomadas con hyperfine, esta vez con 10 ejecuciones de la tarea `check` en cada
herramienta. Todas realizan lo mismo: gofmt -e internal/ > /dev/null

| Herramienta | Media | σ | Mín – Máx |
| --- | --- | --- | --- |
| make | 3.1 ms | 0.8 ms | 1.9 – 4.3 ms |
| xc | 195.1 ms | 3.6 ms | 189.9 – 200.4 ms |
| rex | 3.4 ms | 0.5 ms | 2.6 – 4.5 ms |
| 1build | 3.3 ms | 0.5 ms | 2.9 – 4.5 ms |
| grog | 519.0 ms | 2.0 ms | 516.4 – 524.1 ms |

![Medición de ejecución](../imagenes/ejecucion.png)

## Decisión

Utilizando como criterios los tiempos de ejecución e instalación que he medido con anterioridad, primero descarto grog y xc debido al elevado tiempo de ejecución respecto al resto de herramientas. Me quedarían make, rex y 1build. Todos con unos tiempos de ejecución muy similares, sin embargo destaca uno de los 3, `make`. No es solo el más rápido en ejecución, sino que además viene preinstalado en la mayoría de distribuciones de linux lo que ahorrará en la mayoría de casos el tiempo de instalación. 

Por lo tanto, decisión final: `make`
