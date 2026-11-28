// Package matching runs Emendo's golden matching fixtures against this
// fork's matching code. It is fork-only: see README.md.
package matching

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/osv-scalibr/enricher/vulnmatch/osvlocal"
	"github.com/google/osv-scalibr/extractor"
	archivemeta "github.com/google/osv-scalibr/extractor/filesystem/language/java/archive/metadata"
	apkmeta "github.com/google/osv-scalibr/extractor/filesystem/os/apk/metadata"
	dpkgmeta "github.com/google/osv-scalibr/extractor/filesystem/os/dpkg/metadata"
	"github.com/google/osv-scalibr/purl"
	"github.com/google/osv-scalibr/semantic"
	osvpb "github.com/ossf/osv-schema/bindings/go/osvschema"
	"google.golang.org/protobuf/encoding/protojson"
	"gopkg.in/yaml.v3"
)

type pkgSpec struct {
	Ecosystem string `yaml:"ecosystem"`
	Name      string `yaml:"name"`
	Version   string `yaml:"version"`
	Source    string `yaml:"source"`
}

type testCase struct {
	ID         string   `yaml:"id"`
	Package    pkgSpec  `yaml:"package"`
	Expect     []string `yaml:"expect"`
	Undecided  bool     `yaml:"undecided"`
	Diagnostic bool     `yaml:"diagnostic"`
	Note       string   `yaml:"note"`
}

// TestGoldenMatching requires every case to pass, the diagnostic ones
// included: they are the upstream defects this fork fixes.
func TestGoldenMatching(t *testing.T) {
	cases := loadCases(t)
	advs := loadAdvisories(t)

	for _, c := range cases {
		t.Run(c.ID, func(t *testing.T) {
			pkg, err := adapt(c.Package)
			if err != nil {
				t.Fatalf("adapt(%+v): %v", c.Package, err)
			}

			// The Scanner's adapter reports a pair undecided before matching
			// when semantic cannot parse its ecosystem or version.
			_, parseErr := semantic.Parse(pkg.Version, pkg.Ecosystem().String())
			if undecided := parseErr != nil; undecided != c.Undecided {
				t.Fatalf("undecided = %v (semantic.Parse: %v), want %v; note: %s", undecided, parseErr, c.Undecided, c.Note)
			}

			// Call the matcher for undecided pairs too: the adapter never does,
			// but the fork must not panic on them, and must not match them.
			got := matchIDs(t, advs, pkg)
			want := slices.Sorted(slices.Values(c.Expect))
			if !slices.Equal(got, want) {
				t.Errorf("matched %v, want %v; note: %s", got, want, c.Note)
			}
		})
	}
}

func matchIDs(t *testing.T, advs []*osvpb.Vulnerability, pkg *extractor.Package) (ids []string) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("VulnerabilitiesAffectingPackage panicked: %v", r)
		}
	}()
	for _, v := range osvlocal.VulnerabilitiesAffectingPackage(advs, pkg) {
		ids = append(ids, v.GetId())
	}
	slices.Sort(ids)
	return ids
}

// adapt mirrors the Scanner's package adapter (SPEC-001 §4.3): it builds an
// extractor.Package from a plain package record. OSV-SCALIBR derives the
// ecosystem from PURLType for language packages and from extractor metadata
// for OS packages.
func adapt(spec pkgSpec) (*extractor.Package, error) {
	eco, suffix, _ := strings.Cut(spec.Ecosystem, ":")

	pkg := &extractor.Package{
		Name:    spec.Name,
		Version: spec.Version,
	}

	switch eco {
	case "npm":
		pkg.PURLType = purl.TypeNPM
	case "PyPI":
		pkg.PURLType = purl.TypePyPi
	case "crates.io":
		pkg.PURLType = purl.TypeCargo
	case "Go":
		pkg.PURLType = purl.TypeGolang
	case "Maven":
		// OSV names Maven packages "group:artifact"; OSV-SCALIBR rebuilds that
		// from archive metadata.
		group, artifact, ok := strings.Cut(spec.Name, ":")
		if !ok {
			return nil, fmt.Errorf("maven name %q is not group:artifact", spec.Name)
		}
		pkg.PURLType = purl.TypeMaven
		pkg.Metadata = &archivemeta.Metadata{GroupID: group, ArtifactID: artifact}
	case "Debian":
		pkg.PURLType = purl.TypeDebian
		pkg.Metadata = &dpkgmeta.Metadata{OSID: "debian", OSVersionID: suffix, SourceName: spec.Source}
	case "Ubuntu":
		pkg.PURLType = purl.TypeDebian
		pkg.Metadata = &dpkgmeta.Metadata{OSID: "ubuntu", OSVersionID: trimUbuntuSuffix(suffix), SourceName: spec.Source}
	case "Alpine":
		// OSV writes "Alpine:v3.16"; OSV-SCALIBR adds the "v" itself.
		pkg.PURLType = purl.TypeApk
		pkg.Metadata = &apkmeta.Metadata{OSID: "alpine", OSVersionID: strings.TrimPrefix(suffix, "v"), OriginName: spec.Source}
	case "GitHub Actions":
		// OSV-SCALIBR derives this ecosystem from the pkg:github purl type.
		pkg.PURLType = purl.TypeGithub
	default:
		return nil, fmt.Errorf("ecosystem %q has no OSV-SCALIBR representation", spec.Ecosystem)
	}

	return pkg, nil
}

// trimUbuntuSuffix drops the ":Pro", ":FIPS" and ":LTS" parts of an Ubuntu
// ecosystem suffix, which only os-release metadata carries.
func trimUbuntuSuffix(s string) string {
	for _, marker := range []string{":Pro", ":FIPS", ":LTS"} {
		if i := strings.Index(s, marker); i >= 0 {
			s = s[:i]
		}
	}

	return s
}

func loadCases(t *testing.T) []testCase {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "cases.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []testCase
	if err := yaml.Unmarshal(b, &cases); err != nil {
		t.Fatalf("cases.yaml: %v", err)
	}
	if len(cases) == 0 {
		t.Fatal("cases.yaml has no cases")
	}

	return cases
}

func loadAdvisories(t *testing.T) []*osvpb.Vulnerability {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("testdata", "advisories", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no advisories in testdata/advisories")
	}
	advs := make([]*osvpb.Vulnerability, 0, len(files))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		v := &osvpb.Vulnerability{}
		// DiscardUnknown keeps the records loadable when OSV adds a field
		// ahead of the pinned bindings.
		if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(b, v); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		advs = append(advs, v)
	}

	return advs
}
