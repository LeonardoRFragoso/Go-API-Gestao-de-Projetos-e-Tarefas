package database

import "testing"

func TestEscapeDSNValue_PlainValuePassesThrough(t *testing.T) {
	got := escapeDSNValue("postgres")
	if got != "postgres" {
		t.Fatalf("expected unquoted passthrough, got %q", got)
	}
}

func TestEscapeDSNValue_EmptyValueIsQuoted(t *testing.T) {
	got := escapeDSNValue("")
	if got != "''" {
		t.Fatalf("expected empty value to be quoted as '', got %q", got)
	}
}

func TestEscapeDSNValue_SpaceIsQuoted(t *testing.T) {
	got := escapeDSNValue("s3cr3t pass")
	want := "'s3cr3t pass'"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestEscapeDSNValue_SingleQuoteIsEscaped(t *testing.T) {
	got := escapeDSNValue("o'brien")
	want := `'o\'brien'`
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestEscapeDSNValue_BackslashIsEscaped(t *testing.T) {
	got := escapeDSNValue(`back\slash`)
	want := `'back\\slash'`
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestExtraParamsDSNFragment_EmptyMapProducesNoFragment(t *testing.T) {
	if got := extraParamsDSNFragment(nil); got != "" {
		t.Fatalf("expected empty fragment for nil map, got %q", got)
	}
	if got := extraParamsDSNFragment(map[string]string{}); got != "" {
		t.Fatalf("expected empty fragment for empty map, got %q", got)
	}
}

func TestExtraParamsDSNFragment_AppendsEachPairSortedByKey(t *testing.T) {
	got := extraParamsDSNFragment(map[string]string{
		"sslrootcert":     "/run/secrets/db-ca.pem",
		"connect_timeout": "10",
	})
	want := " connect_timeout=10 sslrootcert=/run/secrets/db-ca.pem"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestExtraParamsDSNFragment_EscapesValuesWithSpecialCharacters(t *testing.T) {
	got := extraParamsDSNFragment(map[string]string{"sslrootcert": "/path with space/ca.pem"})
	want := " sslrootcert='/path with space/ca.pem'"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
