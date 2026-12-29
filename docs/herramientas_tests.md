# Herramientas de test
Se consideran las herramientas para tests unitarios de la categoría
[Testing Frameworks de Awesome Go](https://awesome-go.com/testing-frameworks/)
y las que incluye Go.

No se incluyen las herramientas para otros fines como HTTP, bases de datos o JSON.

## Criterios de aceptación
Se descarta una herramienta externa si está archivada, lleva al menos un año sin publicar nueva versión, no funciona con `go test`
o necesita escribir en el directorio de los fuentes.

## Criterios de comparación
### Aserciones
- Información que muestra al fallar: fichero y línea, valor esperado y valor obtenido.
- Comparación de estructuras con campos privados sin configuración (sí o no).
- Líneas necesarias para comprobar el tipo de un error.
- Tiempo medio de ejecución del mismo test.

### Framework
- Permite preparar datos nuevos para cada subtest (sí o no).
- El fallo indica el nombre del caso que ha fallado (sí o no).
- Líneas necesarias para escribir el mismo test con dos casos.
- Tiempo medio de ejecución del mismo test.

### Ejecución
- Resume los tests pasados, fallados y omitidos.
- Mide la cobertura (sí o no).
- Permite ejecutar los tests en orden aleatorio (sí o no).
- Tiempo medio de ejecución del mismo test.

## Candidatas
- Como bibliotecas de aserciones se comparan testify, go-testdeep, gomega, should
y got.
- Como frameworks de test se comparan testing, ginkgo, testcase, testo y
axiom.
- Para la ejecución se comparan go test, la CLI de ginkgo y go test
acompañado de tparse, que no ejecuta los tests, sino que resume su salida.

Los tiempos se miden con hyperfine y sin caché de tests. Si la diferencia entre
dos es menor que su variación, se consideran iguales.

## Resultados de aserciones

### Información al fallar y código necesario
testify, go-testdeep, gomega y got muestran el fichero y línea y los dos valores
comparados, mientras que should muestra `{}` en ambos. Todas comparan los campos
privados sin configuración. Para comprobar el tipo de un error, go-testdeep y
gomega necesitan una línea, y testify, should y got necesitan dos.

![Salidas de testify y go-testdeep](../imagenes/testify_testdeep.png)
![Salidas de gomega y should](../imagenes/gomega_should.png)
![Salida de got](../imagenes/got.png)

### Tiempos
- should: 282,3 ± 4,0 ms
- go-testdeep: 304,1 ± 3,8 ms
- testify: 358,0 ± 7,1 ms
- got: 361,3 ± 4,3 ms
- gomega: 372,4 ± 3,9 ms

![Tiempos de las aserciones](../imagenes/tiempo_aserciones.png)

### Pruebas realizadas
Con cada biblioteca se han escrito los mismos dos tests. El primero falla a
propósito para ver el mensaje, y el segundo comprueba el tipo de un error. Los
tiempos se miden solo sobre el segundo.

```go
func TestFranjaDistinta(t *testing.T) {
	esperada := Franja{dia: time.Tuesday, inicio: 9 * time.Hour, fin: 13 * time.Hour}
	obtenida := Franja{dia: time.Tuesday, inicio: 9 * time.Hour, fin: 14 * time.Hour}
	assert.Equal(t, esperada, obtenida)
}

func TestTipoDeError(t *testing.T) {
	var err error = SinHuecoError{Peticion{servicio: CeraCompleta}}
	var objetivo SinHuecoError
	assert.ErrorAs(t, err, &objetivo)
}
```

El ejemplo usa testify. En las demás cambian estas comprobaciones:

```go
// go-testdeep
td.Cmp(t, obtenida, esperada)
td.Cmp(t, err, td.Isa(SinHuecoError{}))

// gomega
gomega.NewWithT(t).Expect(obtenida).To(gomega.Equal(esperada))
gomega.NewWithT(t).Expect(err).To(gomega.BeAssignableToTypeOf(SinHuecoError{}))

// should
should.BeEqual(t, obtenida, esperada)
var objetivo SinHuecoError
should.BeErrorAs(t, err, &objetivo)

// got
got.T(t).Equal(obtenida, esperada)
var objetivo SinHuecoError
got.T(t).True(errors.As(err, &objetivo))
```
## Resultados de frameworks

### Pruebas realizadas
Con cada framework se ha escrito el mismo test con dos casos, que comprueba el
mensaje de `SinHuecoError`. Cada caso crea sus propios datos y se comprueba con
un `if`, sin biblioteca de aserciones. Para ver el fallo se cambia el mensaje
esperado desde la línea de órdenes, sin modificar el test.

Versión con testing:

```go
func TestMensaje(t *testing.T) {
	casos := map[string]Servicio{"facial": LimpiezaFacial, "cera": CeraCompleta}
	for nombre, servicio := range casos {
		t.Run(nombre, func(t *testing.T) {
			peticion := Peticion{servicio: servicio}
			err := SinHuecoError{peticion}
			if err.Error() != prefijo+servicio.nombre {
				t.Errorf("mensaje incorrecto: %q", err.Error())
			}
		})
	}
}
```

En los demás cambia la forma de declarar los casos: ginkgo usa `DescribeTable` y
`Entry`; testcase, `Context`, `Let` y `Test`; testo, `testo.Test`, y axiom,
`RunCase`.

### Datos, nombre del caso y código necesario
Los cinco permiten crear datos nuevos en cada caso y muestran en el fallo el
nombre del caso. Las líneas de cada test son:

- testing: 14
- testo: 17
- ginkgo: 19
- axiom: 19
- testcase: 22

![Fallos con testing y ginkgo](../imagenes/testing_ginko.png)
![Fallos con testcase, testo y axiom](../imagenes/testcase_testo_axiom.png)

### Tiempos
- testing: 281,1 ± 3,3 ms
- axiom: 293,6 ± 6,3 ms
- testo: 305,5 ± 4,5 ms
- ginkgo: 456,4 ± 5,1 ms
- testcase: 692,6 ± 5,4 ms

![Tiempos de los frameworks](../imagenes/tiempos_frameworks.png)

## Resultados de ejecución

### Pruebas realizadas
Se han ejecutado con las tres los mismos tests escritos con testing: uno pasa,
otro falla si se define la variable `FALLAR` y otro se omite. Además, se ejecutan
quitando el permiso de escritura al directorio de los fuentes.

### Resumen, cobertura, orden y escritura
- go test: muestra el resultado de cada test con `-v`, pero no los cuenta. Mide
  la cobertura, permite el orden aleatorio y funciona sin escribir en los
  fuentes.
- go test con tparse: cuenta los pasados, fallados y omitidos. Mide la
  cobertura, permite el orden aleatorio y funciona sin escribir en los fuentes.
- CLI de ginkgo: con tests de testing no cuenta los resultados ni permite el
  orden aleatorio. Mide la cobertura, pero falla si no puede escribir en el
  directorio de los fuentes, por lo que queda descartada.

![Salidas de la CLI de ginkgo](../imagenes/ginkgo.png)
![Salidas de go test y tparse](../imagenes/gotest_tparse.png)

### Tiempos
- go test con tparse: 270,6 ± 3,3 ms
- go test: 283,5 ± 3,1 ms
- CLI de ginkgo: 499,3 ± 9,8 ms

La diferencia entre las dos primeras se mantiene al repetir la medida en orden
inverso (272,0 ± 3,1 ms frente a 280,6 ± 3,4 ms).

![Tiempos de ejecución](../imagenes/tiempos_ejecucion.png)

## Decisión
- Aserciones: `go-testdeep`. should es más rápida, pero al fallar no muestra los
  valores. De las demás, go-testdeep es la más rápida y comprueba el tipo de un
  error en una sola línea. Además, su salida es de las más claras, ya que señala
  con colores el campo que difiere.
- Framework: `testing`. Es el más rápido y el que necesita menos líneas, además cumple
  el resto de criterios igual que los demás.
- Ejecución: `go test` con tparse. Es la más rápida y la única que cuenta los
  tests pasados, fallados y omitidos. Como tparse solo resume la salida de
  go test, se puede prescindir de él y usar go test solo cuando convenga.
