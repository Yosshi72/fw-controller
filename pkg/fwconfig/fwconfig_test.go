package fwconfig

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRulesReader(t *testing.T) {
	file := filepath.Join(t.TempDir(), "demo.rule")
	rules := `oifname "eth-a" jump ZONE_TRUST;
oifname "eth-b" jump ZONE_TRUST;
oifname "eth-c" jump ZONE_TRUST;
oifname "vsix-bb" jump ZONE_UNTRUST;
`
	if err := os.WriteFile(file, []byte(rules), 0600); err != nil {
		t.Fatal(err)
	}
	type args struct {
		configFile string
	}
	tests := []struct {
		name    string
		args    args
		want    []string
		want1   string
		want2   []string
		wantErr bool
	}{
		{
			"case1: read fw.rules",
			args{file},
			[]string{"eth-a", "eth-b", "eth-c"},
			"vsix-bb",
			nil,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1, got2, err := RulesReader(tt.args.configFile)
			if (err != nil) != tt.wantErr {
				t.Errorf("RulesReader() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RulesReader() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("RulesReader() got1 = %v, want %v", got1, tt.want1)
			}
			if !reflect.DeepEqual(got2, tt.want2) {
				t.Errorf("RulesReader() got2 = %v, want %v", got2, tt.want2)
			}
		})
	}
}

func Test_updateZone(t *testing.T) {
	type args struct {
		zoneMap     map[string]interface{}
		trustZone   []string
		untrustZone string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := UpdateZone(tt.args.zoneMap, tt.args.trustZone, tt.args.untrustZone); (err != nil) != tt.wantErr {
				t.Errorf("updateZone() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMatchElements(t *testing.T) {
	type args struct {
		slice1 []string
		slice2 []string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			"case1: Unordered match",
			args{[]string{"eth-a", "eth-b", "eth-c"}, []string{"eth-c", "eth-a", "eth-b"}},
			true,
		},
		{
			"case2: Different number of elements",
			args{[]string{"eth-a", "eth-b", "eth-c"}, []string{"eth-a", "eth-b"}},
			false,
		},
		{
			"case3: Elements have different values",
			args{[]string{"eth-a", "eth-b", "eth-c"}, []string{"eth-c", "eth-A", "eth-b"}},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MatchElements(tt.args.slice1, tt.args.slice2); got != tt.want {
				t.Errorf("MatchElements() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_RuleUpdate(t *testing.T) {
	type args struct {
		containername string
		tmpPath       string
		filePath      string
		newUntrustIf  string
		newTrustIf    []string
		newMgmtAddr   []string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
		{
			"case1: read fw.rules",
			args{
				"container1",
				filepath.Join("..", "..", "fw", "fw-template.rule"),
				filepath.Join(t.TempDir(), "demo.rule"),
				"vsix-bb",
				[]string{"eth-a", "eth-b"},
				[]string{"2001:db8:10:20::/64", "2001:db8:10:30::/64"}},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := RuleUpdate(tt.args.containername, tt.args.tmpPath, tt.args.filePath, tt.args.newUntrustIf, tt.args.newTrustIf, tt.args.newMgmtAddr); (err != nil) != tt.wantErr {
				t.Errorf("RuleUpdate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				trust, untrust, addrs, err := RulesReader(tt.args.filePath)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(trust, tt.args.newTrustIf) ||
					untrust != tt.args.newUntrustIf ||
					!reflect.DeepEqual(addrs, tt.args.newMgmtAddr) {
					t.Errorf("unexpected updated rules: trust=%v untrust=%q addresses=%v", trust, untrust, addrs)
				}
			}
		})
	}
}
