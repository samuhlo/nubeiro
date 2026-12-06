package main

import (
	"strings"
	"testing"
)

func TestCronologiaDeUnAutoScaling(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	p.hay = func(string) bool { return true }
	p.responde("aws autoscaling describe-auto-scaling-groups --auto-scaling-group-names ASG-A2-Web"+awsAcademy,
		`{"AutoScalingGroups":[{"MinSize":2,"DesiredCapacity":4,"MaxSize":4,"Instances":[{"LifecycleState":"InService"},{"LifecycleState":"InService"},{"LifecycleState":"Pending"}]}]}`)
	p.responde("aws autoscaling describe-scaling-activities --auto-scaling-group-name ASG-A2-Web --max-items 20"+awsAcademy, `{"Activities":[
		{"StartTime":"2026-11-26T09:33:29Z","StatusCode":"Successful","Description":"Launching a new EC2 instance: i-095f"},
		{"StartTime":"2026-11-26T09:33:28Z","StatusCode":"Successful","Description":"Launching a new EC2 instance: i-8c05"}]}`)
	p.responde("aws cloudwatch describe-alarm-history --history-item-type StateUpdate --max-items 100"+awsAcademy, `{"AlarmHistoryItems":[
		{"Timestamp":"2026-11-26T09:55:43Z","AlarmName":"TargetTracking-ASG-A2-Web-AlarmLow-1","HistorySummary":"Alarm updated from OK to ALARM"},
		{"Timestamp":"2026-11-26T09:40:00Z","AlarmName":"cpu-alta-otra","HistorySummary":"Alarm updated from OK to ALARM"},
		{"Timestamp":"2026-11-26T09:33:26Z","AlarmName":"TargetTracking-ASG-A2-Web-AlarmHigh-2","HistorySummary":"Alarm updated from OK to ALARM"}]}`)
	if codigo := p.correr("pieza", "auto-scaling-cronologia", "--valor", "asg_nombre=ASG-A2-Web", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	// De la más vieja a la más nueva, y solo las alarmas de este grupo.
	want := "" +
		"[ok]   capacidad                mínimo 2 · deseado 4 · máximo 4 · 2 en servicio\n" +
		"[ok]   actividades              2026-11-26T09:33:28Z · Successful · Launching a new EC2 instance: i-8c05\n" +
		"       2026-11-26T09:33:29Z · Successful · Launching a new EC2 instance: i-095f\n" +
		"[ok]   alarmas de la política   2026-11-26T09:33:26Z · TargetTracking-ASG-A2-Web-AlarmHigh-2 · Alarm updated from OK to ALARM\n" +
		"       2026-11-26T09:55:43Z · TargetTracking-ASG-A2-Web-AlarmLow-1 · Alarm updated from OK to ALARM\n" +
		"hecha · 3 de 3 · ejecución 0001\n"
	if !strings.HasSuffix(p.sal.String(), want) {
		t.Errorf("salida:\n%s\nquiero al final:\n%s", p.sal, want)
	}
}
