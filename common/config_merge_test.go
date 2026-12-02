package common

import "testing"

func TestWriteConfigFileRoundTripKeepsOtherKeys(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := WriteConfigFile(map[string]string{"OAUTH_ACCESS_TOKEN": "x", "COMPANIES": "a,b", "DEFAULT_WORKSPACE_ID": "w"}); err != nil {
		t.Fatal(err)
	}
	v, err := ReadConfigFile()
	if err != nil {
		t.Fatal(err)
	}
	v["CLIENT_ID"] = "c"
	if err := WriteConfigFile(v); err != nil {
		t.Fatal(err)
	}
	got, _ := ReadConfigFile()
	if got["OAUTH_ACCESS_TOKEN"] != "x" || got["COMPANIES"] != "a,b" || got["DEFAULT_WORKSPACE_ID"] != "w" || got["CLIENT_ID"] != "c" {
		t.Fatalf("lost keys: %v", got)
	}
}
