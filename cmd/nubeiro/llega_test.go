package main

import (
	"strings"
	"testing"
)

// conMaquinaQueNoLlega da una máquina encendida, con ip pública y ruta a
// internet, cuyo grupo solo abre el 22: al 80 no se llega.
func conMaquinaQueNoLlega(t *testing.T, p *prueba) {
	t.Helper()
	conMaquinas(t, p)
	p.responde("curl -s -m 5 https://checkip.amazonaws.com", "83.44.12.7\n")
	p.responde("aws ec2 describe-instances --instance-ids i-pub"+awsAcademy, `{"Reservations":[{"Instances":[{"InstanceId":"i-pub","State":{"Name":"running"},
		"PublicIpAddress":"54.1.2.3","SubnetId":"subnet-1","VpcId":"vpc-1","SecurityGroups":[{"GroupId":"sg-1"},{"GroupId":"sg-2"}]}]}]}`)
	p.responde("aws ec2 describe-instance-status --instance-ids i-pub"+awsAcademy, `{"InstanceStatuses":[{"InstanceStatus":{"Status":"ok"}}]}`)
	p.responde("aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-1"+awsAcademy, `{"RouteTables":[
		{"Associations":[{"Main":true}],"Routes":[{"DestinationCidrBlock":"10.0.0.0/16","GatewayId":"local"}]},
		{"Associations":[{"SubnetId":"subnet-1","Main":false}],"Routes":[{"DestinationCidrBlock":"10.0.0.0/16","GatewayId":"local"},{"DestinationCidrBlock":"0.0.0.0/0","GatewayId":"igw-1"}]}]}`)
	p.responde("aws ec2 describe-security-group-rules --filters Name=group-id,Values=sg-1,sg-2"+awsAcademy, `{"SecurityGroupRules":[
		{"IsEgress":false,"IpProtocol":"tcp","FromPort":22,"ToPort":22,"CidrIpv4":"0.0.0.0/0"},
		{"IsEgress":true,"IpProtocol":"-1","FromPort":-1,"ToPort":-1,"CidrIpv4":"0.0.0.0/0"}]}`)
	p.responde("aws ec2 describe-network-acls --filters Name=association.subnet-id,Values=subnet-1"+awsAcademy, `{"NetworkAcls":[{"Entries":[
		{"Egress":false,"RuleAction":"allow","Protocol":"-1"},{"Egress":true,"RuleAction":"allow","Protocol":"-1"}]}]}`)
}

func TestLlegaDiceDondeSeCorta(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinaQueNoLlega(t, p)
	if codigo := p.correr("llega", "ec2-web", "--puerto", "80"); codigo != 1 {
		t.Fatalf("algo no cumple: código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"nubeiro · academy · us-east-1 · 4712…8830 · comprobar · por qué no llego a una máquina\n",
		"[ok]   está encendida",
		"[ok]   tiene ip pública",
		"[ok]   las comprobaciones de estado pasan",
		"[ok]   su subred sale a internet por un internet gateway",
		"[ERR] :: NO_CUMPLE :: comprobación: un grupo de seguridad deja entrar al puerto · reason: es «false» y se esperaba «true» · ábrelo: nubeiro pieza regla-mi-ip --valor grupo_id=sg-1 --valor puerto=80 --si\n",
		"[ok]   la nacl de su subred deja entrar al puerto",
		"[ok]   la nacl deja salir la respuesta",
		"[--]   algo escucha dentro",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
}

func TestLlegaCuandoTodoEstaBien(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinaQueNoLlega(t, p)
	if codigo := p.correr("llega", "i-pub"); codigo != 0 {
		t.Fatalf("al 22 sí se llega: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[ok]   la regla vale para tu ip o para todos") || strings.Contains(p.sal.String(), "[ERR]") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestLlegaSinRutaAInternet(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinaQueNoLlega(t, p)
	// La subred usa la tabla principal, que no tiene salida.
	p.responde("aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-1"+awsAcademy, `{"RouteTables":[
		{"Associations":[{"Main":true}],"Routes":[{"DestinationCidrBlock":"10.0.0.0/16","GatewayId":"local"}]}]}`)
	p.correr("llega", "ec2-web")
	if !strings.Contains(p.sal.String(), "[ERR] :: NO_CUMPLE :: comprobación: su subred sale a internet por un internet gateway · reason: es «false» y se esperaba «true» · su tabla de rutas no tiene 0.0.0.0/0 hacia un internet gateway: nubeiro ver subred subnet-1") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestLlegaAUnBalanceadorSinDestinosSanos(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	arn := "arn:aws:elasticloadbalancing:us-east-1:471200008830:loadbalancer/app/alb-web/1"
	tg := "arn:aws:elasticloadbalancing:us-east-1:471200008830:targetgroup/tg-web/2"
	p.responde("curl -s -m 5 https://checkip.amazonaws.com", "83.44.12.7\n")
	p.responde("aws elbv2 describe-load-balancers"+awsAcademy, `{"LoadBalancers":[{"LoadBalancerArn":"`+arn+`","LoadBalancerName":"alb-web"}]}`)
	p.responde("aws elbv2 describe-load-balancers --load-balancer-arns "+arn+awsAcademy,
		`{"LoadBalancers":[{"DNSName":"alb-web-1.elb.amazonaws.com","Scheme":"internet-facing","State":{"Code":"active"},"SecurityGroups":["sg-alb"]}]}`)
	p.responde("aws elbv2 describe-listeners --load-balancer-arn "+arn+awsAcademy, `{"Listeners":[{"Port":80,"DefaultActions":[{"TargetGroupArn":"`+tg+`"}]}]}`)
	p.responde("aws ec2 describe-security-group-rules --filters Name=group-id,Values=sg-alb"+awsAcademy,
		`{"SecurityGroupRules":[{"IsEgress":false,"IpProtocol":"tcp","FromPort":80,"ToPort":80,"CidrIpv4":"0.0.0.0/0"}]}`)
	p.responde("aws elbv2 describe-target-health --target-group-arn "+tg+awsAcademy, `{"TargetHealthDescriptions":[{"TargetHealth":{"State":"unhealthy"}}]}`)
	p.responde("curl -s -m 5 -I http://alb-web-1.elb.amazonaws.com:80", "HTTP/1.1 502 Bad Gateway\n")
	if codigo := p.correr("llega", "alb-web"); codigo != 1 {
		t.Fatalf("sin destinos sanos no cumple: código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"comprobar · por qué no llego a un balanceador\n",
		"[ok]   está activo",
		"[ok]   su grupo de seguridad deja entrar al puerto",
		"[ERR] :: NO_CUMPLE :: comprobación: tiene destinos sanos · reason: es «false» y se esperaba «true» · ninguno sano y el balanceador da 502 o 503",
		"[ok]   contesta por http",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
}

func TestLlegaDiceLoQueFalta(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	if codigo := p.correr("llega"); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: FALTA_RECURSO :: reason: di a qué: nubeiro llega <máquina o balanceador> [--puerto n]") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	if codigo := p.correr("llega", "nadie"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: NO_EXISTE :: recurso: nadie") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}
