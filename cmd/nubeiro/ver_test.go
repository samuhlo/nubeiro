package main

import (
	"strings"
	"testing"
)

// conExplorar da una cuenta con dos vpc y una subred, y solo esos tipos.
func conExplorar(t *testing.T, p *prueba) {
	t.Helper()
	conPerfiles(p)
	p.responde("aws ec2 describe-vpcs"+awsAcademy, `{"Vpcs":[{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16","IsDefault":false,"Tags":[{"Key":"Name","Value":"cloud-samu"}]},{"VpcId":"vpc-d","CidrBlock":"172.31.0.0/16","IsDefault":true}]}`)
	p.responde("aws ec2 describe-vpcs --vpc-ids vpc-1"+awsAcademy, `{"Vpcs":[{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16","State":"available","IsDefault":false,"Tags":[{"Key":"Name","Value":"cloud-samu"},{"Key":"Owner","Value":"samuel_l"}]}]}`)
	p.responde("aws ec2 describe-subnets --filters Name=vpc-id,Values=vpc-1"+awsAcademy, `{"Subnets":[{"SubnetId":"subnet-1","CidrBlock":"10.0.1.0/24","AvailabilityZone":"us-east-1a","Tags":[{"Key":"Name","Value":"cloud-publica"}]}]}`)
	p.responde("aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-1"+awsAcademy, `{"RouteTables":[]}`)
	p.responde("aws ec2 describe-internet-gateways --filters Name=attachment.vpc-id,Values=vpc-1"+awsAcademy, `{"InternetGateways":[{"InternetGatewayId":"igw-1"}]}`)
	p.responde("aws ec2 describe-security-groups --filters Name=vpc-id,Values=vpc-1"+awsAcademy, `{"SecurityGroups":[]}`)
	p.responde("aws ec2 describe-instances --filters Name=vpc-id,Values=vpc-1"+awsAcademy, `{"Reservations":[]}`)
}

func TestVerUnaLista(t *testing.T) {
	p := nuevaPrueba(t)
	conExplorar(t, p)
	if codigo := p.correr("ver", "vpc"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"nubeiro · academy · us-east-1 · 4712…8830 · ver · vpc\n",
		"  vpc-1   cloud-samu   10.0.0.0/16     false\n",
		"  vpc-d                172.31.0.0/16   true\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
}

func TestVerUnRecurso(t *testing.T) {
	p := nuevaPrueba(t)
	conExplorar(t, p)
	if codigo := p.correr("ver", "vpc", "vpc-1"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"nubeiro · academy · us-east-1 · 4712…8830 · ver · vpc · cloud-samu\n",
		"[ok]   id            vpc-1                              [EC2]\n",
		"[ok]   cidr          10.0.0.0/16                        [EC2]\n",
		"[ok]   etiquetas     Name=cloud-samu · Owner=samuel_l   [EC2]\n",
		"subredes\n  subnet-1   cloud-publica\n",
		"internet gateway\n  igw-1\n",
		"consola: https://us-east-1.console.aws.amazon.com/vpcconsole/home?region=us-east-1#VpcDetails:VpcId=vpc-1\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	if strings.Contains(p.sal.String(), "tablas de rutas") {
		t.Error("lo relacionado vacío no sale")
	}
}

func TestVerUnTipoQueNoExiste(t *testing.T) {
	p := nuevaPrueba(t)
	conExplorar(t, p)
	if codigo := p.correr("ver", "nada"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: NO_EXISTE :: tipo: nada · reason: no hay ningún tipo de recurso «nada»") {
		t.Errorf("código %d, %q", codigo, p.err)
	}
}
