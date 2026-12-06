package ejecucion

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/valores"
)

func cuantas(pedidas []string, trozo string) int {
	n := 0
	for _, p := range pedidas {
		if strings.Contains(p, trozo) {
			n++
		}
	}
	return n
}

func (b *banco) restaurar(t *testing.T, numero string) (*Ejecucion, *valores.Formulario) {
	t.Helper()
	ej, err := Leer(filepath.Join(b.dir, numero))
	if err != nil {
		t.Fatal(err)
	}
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	f, err := Restaurar(ej, b.nube, perfil)
	if err != nil {
		t.Fatal(err)
	}
	return ej, f
}

func TestSeguirTrasCorregirUnValorNoDuplicaNada(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.falla("aws ec2 run-instances --instance-type t3.large"+fin, 254,
		"An error occurred (UnauthorizedOperation) when calling the RunInstances operation: no")
	ej, f := b.nueva(t, func(f *valores.Formulario) { f.Cambiar("tipo", "t3.large") })
	if err := b.motor.Ejecutar(context.Background(), ej, f); err == nil {
		t.Fatal("esperaba el fallo")
	}

	ej2, f2 := b.restaurar(t, ej.Numero)
	if f2.Texto("tipo") != "t3.large" || f2.Valor("tipo").Origen != valores.Tu {
		t.Fatalf("los valores vuelven como estaban: %s [%s]", f2.Texto("tipo"), f2.Valor("tipo").Origen)
	}
	if err := f2.Cambiar("tipo", "t3.micro"); err != nil {
		t.Fatal(err)
	}
	ej2.ApuntarValores(f2)
	if err := b.motor.Ejecutar(context.Background(), ej2, f2); err != nil {
		t.Fatalf("%v\n%q", err, b.doble.Pedidas)
	}
	if n := cuantas(b.doble.Pedidas, "create-vpc"); n != 1 {
		t.Errorf("la vpc se creó %d veces", n)
	}
	if n := cuantas(b.doble.Pedidas, "authorize"); n != 2 {
		t.Errorf("las reglas se crearon %d veces", n)
	}
	if ej2.Estado != Hecha || ej2.Guardados["maquina_id"] != "i-1" || ej2.Guardados["vpc_id"] != "vpc-1" {
		t.Errorf("estado %s, guardados %v", ej2.Estado, ej2.Guardados)
	}
	leida, _ := Leer(ej2.Dir())
	for _, v := range leida.Valores {
		if v.Nombre == "tipo" && v.Dato.Texto != "t3.micro" {
			t.Errorf("el valor corregido queda apuntado: %+v", v)
		}
	}
}

func TestSeguirDesdeUnaEsperaNoRepiteLaOrden(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.doble.Secuencias["aws s3control get --name p"+finOregon] = []orden.Respuesta{
		{Codigo: 254, Error: []byte("An error occurred (ExpiredToken) when calling the Get operation: expired")},
	}
	ej, f := b.nueva(t, nil)
	b.motor.Ejecutar(context.Background(), ej, f)
	if !ej.Paso("oregon").Tramos[0].Esperando {
		t.Fatal("tenía que quedarse esperando")
	}

	b.doble.Secuencias["aws s3control get --name p"+finOregon] = []orden.Respuesta{
		{Salida: []byte(`{"Status":"READY","Alias":"m1.mrap"}`)},
	}
	ej2, f2 := b.restaurar(t, ej.Numero)
	if err := b.motor.Ejecutar(context.Background(), ej2, f2); err != nil {
		t.Fatal(err)
	}
	if n := cuantas(b.doble.Pedidas, "s3control create"); n != 1 {
		t.Errorf("la orden se lanzó %d veces", n)
	}
	if ej2.Guardados["alias"] != "m1.mrap" {
		t.Errorf("guardados = %v", ej2.Guardados)
	}
}

// hecha ejecuta la receta entera y devuelve la ejecución.
func (b *banco) hecha(t *testing.T) *Ejecucion {
	t.Helper()
	b.cuentaVacia()
	ej, f := b.nueva(t, nil)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	b.doble.Pedidas = nil
	return ej
}

func (b *banco) borrados() {
	for _, o := range []string{
		"aws s3control delete --name p" + finOregon,
		"aws ec2 terminate-instances --instance-ids i-1" + fin,
		"aws ec2 wait instance-terminated --instance-ids i-1" + fin,
		"aws ec2 revoke --id r-80" + fin,
		"aws ec2 revoke --id r-22" + fin,
		"aws ec2 delete-vpc --vpc-id vpc-1" + fin,
	} {
		b.responde(o, "")
	}
}

func TestLimpiarPideElNumero(t *testing.T) {
	b := nuevoBanco(t)
	ej := b.hecha(t)
	err := b.motor.Limpiar(context.Background(), ej, "7")
	if err == nil || err.Error() != "para borrar hay que escribir 0001" || len(b.doble.Pedidas) != 0 {
		t.Errorf("err = %v, pedidas = %q", err, b.doble.Pedidas)
	}
}

func TestLimpiarBorraEnOrdenInversoYEnSuRegion(t *testing.T) {
	b := nuevoBanco(t)
	ej := b.hecha(t)
	b.borrados()
	if err := b.motor.Limpiar(context.Background(), ej, "0001"); err != nil {
		t.Fatalf("%v\n%q", err, b.doble.Pedidas)
	}
	want := []string{
		"aws s3control delete --name p" + finOregon,
		"aws ec2 terminate-instances --instance-ids i-1" + fin,
		"aws ec2 wait instance-terminated --instance-ids i-1" + fin,
		"aws ec2 revoke --id r-80" + fin,
		"aws ec2 revoke --id r-22" + fin,
		"aws ec2 delete-vpc --vpc-id vpc-1" + fin,
	}
	if strings.Join(b.doble.Pedidas, "\n") != strings.Join(want, "\n") {
		t.Errorf("pedidas:\n%s", strings.Join(b.doble.Pedidas, "\n"))
	}
	if ej.Estado != Limpiada {
		t.Errorf("estado = %s", ej.Estado)
	}
	if leida, _ := Leer(ej.Dir()); leida.Estado != Limpiada {
		t.Errorf("en disco: %s", leida.Estado)
	}
}

func TestLimpiarQueFallaSigueDondeSeQuedo(t *testing.T) {
	b := nuevoBanco(t)
	ej := b.hecha(t)
	b.borrados()
	b.falla("aws ec2 revoke --id r-22"+fin, 254, "An error occurred (DependencyViolation) when calling the Revoke operation: en uso")
	err := b.motor.Limpiar(context.Background(), ej, "0001")
	if err == nil || !strings.Contains(err.Error(), "DependencyViolation") {
		t.Fatalf("err = %v", err)
	}
	if ej.Estado == Limpiada {
		t.Error("no está limpia")
	}
	b.doble.Pedidas = nil
	b.borrados()
	ej2, _ := b.restaurar(t, ej.Numero)
	if err := b.motor.Limpiar(context.Background(), ej2, "0001"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(b.doble.Pedidas, "\n") != "aws ec2 revoke --id r-22"+fin+"\naws ec2 delete-vpc --vpc-id vpc-1"+fin {
		t.Errorf("solo lo que faltaba:\n%s", strings.Join(b.doble.Pedidas, "\n"))
	}
}

func TestLimpiarLoQueYaNoExisteCuentaComoBorrado(t *testing.T) {
	b := nuevoBanco(t)
	ej := b.hecha(t)
	b.borrados()
	b.falla("aws ec2 delete-vpc --vpc-id vpc-1"+fin, 254, "An error occurred (InvalidVpcID.NotFound) when calling the DeleteVpc operation: no está")
	if err := b.motor.Limpiar(context.Background(), ej, "0001"); err != nil {
		t.Fatal(err)
	}
	if ej.Estado != Limpiada {
		t.Errorf("estado = %s", ej.Estado)
	}
}

func TestDeshaceConVariasOrdenes(t *testing.T) {
	r, err := archivo.LeerReceta([]byte("receta: x\npasos:\n  - id: m\n    orden: aws a\n    deshace:\n      - aws b\n      - aws c\n"))
	if err != nil {
		t.Fatal(err)
	}
	if d := r.Pasos[0].Deshace; len(d) != 2 || d[1] != "aws c" {
		t.Errorf("deshace = %q", d)
	}
	_ = fstest.MapFS{}
}

func TestPausaEntrePasosDejaLaEjecucionAMedias(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.motor.Pausa = func() bool { return len(b.doble.Pedidas) >= 3 }
	ej, f := b.nueva(t, nil)
	err := b.motor.Ejecutar(context.Background(), ej, f)
	if !errors.Is(err, ErrPausa) || ej.Estado != AMedias {
		t.Fatalf("err %v, estado %s", err, ej.Estado)
	}
	if ej.Paso("vpc").Estado != Hecho || ej.Paso("reglas").Estado == Hecho {
		t.Errorf("vpc %s, reglas %s", ej.Paso("vpc").Estado, ej.Paso("reglas").Estado)
	}
	b.motor.Pausa = nil
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if n := cuantas(b.doble.Pedidas, "create-vpc"); n != 1 {
		t.Errorf("vpc creada %d veces", n)
	}
}

func TestSaltarUnPasoFallado(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.falla("aws ec2 run-instances --instance-type t3.micro"+fin, 254, "An error occurred (UnauthorizedOperation) when calling the RunInstances operation: no")
	ej, f := b.nueva(t, nil)
	b.motor.Ejecutar(context.Background(), ej, f)
	if err := ej.SaltarPaso("maquina"); err != nil {
		t.Fatal(err)
	}
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if ej.Paso("maquina").Estado != Saltado || ej.Estado != Hecha {
		t.Errorf("maquina %s, estado %s", ej.Paso("maquina").Estado, ej.Estado)
	}
	if err := ej.SaltarPaso("nada"); err == nil {
		t.Error("un paso que no existe no se salta")
	}
}
