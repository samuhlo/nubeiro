package orden

import (
	"reflect"
	"testing"
)

func TestPartir(t *testing.T) {
	casos := []struct {
		orden string
		args  []string
	}{
		{"aws --version", []string{"aws", "--version"}},
		{"  aws   sts  get-caller-identity \n", []string{"aws", "sts", "get-caller-identity"}},
		{
			"aws ec2 create-vpc --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=cloud samu}]'",
			[]string{"aws", "ec2", "create-vpc", "--tag-specifications", "ResourceType=vpc,Tags=[{Key=Name,Value=cloud samu}]"},
		},
		{`curl -s "http://x/a b"`, []string{"curl", "-s", "http://x/a b"}},
		{`echo "di \"hola\""`, []string{"echo", `di "hola"`}},
		{`echo a\ b`, []string{"echo", "a b"}},
		{"echo ''", []string{"echo", ""}},
		{"aws ec2 a \\\n  --b c", []string{"aws", "ec2", "a", "--b", "c"}},
	}
	for _, c := range casos {
		got, err := Partir(c.orden)
		if err != nil {
			t.Errorf("Partir(%q): error %v", c.orden, err)
			continue
		}
		if !reflect.DeepEqual(got, c.args) {
			t.Errorf("Partir(%q) = %q, quiero %q", c.orden, got, c.args)
		}
	}
}

func TestPartirComillaSinCerrar(t *testing.T) {
	if _, err := Partir("aws 'sin cerrar"); err == nil {
		t.Fatal("esperaba error por comilla sin cerrar")
	}
}

func TestPartirVacia(t *testing.T) {
	if _, err := Partir("   "); err == nil {
		t.Fatal("esperaba error por orden vacía")
	}
}
