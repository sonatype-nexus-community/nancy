//
// Copyright 2018-present Sonatype Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package parse

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/sonatype-nexus-community/nancy/v2/types"
)

func TestGoListJson(t *testing.T) {
	goListJSONFile, err := os.Open("testdata/golistjson.out")
	if err != nil {
		t.Error(err)
	}

	deps, err := GoListAgnostic(goListJSONFile, DefaultMaxStdInBytes)
	if err != nil {
		t.Error(err)
	}
	if len(deps.Projects) != 48 {
		t.Errorf("Unsuccessfully parsed go list -json -m all output, 48 dependencies were expected, but %d encountered", len(deps.Projects))
	}
}

func TestGoListDepsJson(t *testing.T) {
	goListFile, err := os.Open("testdata/golistdependenciesjson.out")
	if err != nil {
		t.Error(err)
	}

	deps, err := GoListAgnostic(goListFile, DefaultMaxStdInBytes)
	if err != nil {
		t.Error(err)
	}
	if len(deps.Projects) != 112 {
		t.Errorf("Unsuccessfully parsed go list -deps -json ./... output, 112 dependencies were expected, but %d encountered", len(deps.Projects))
	}
}

func TestGoListDepsJsonReplace(t *testing.T) {
	goListFile, err := os.Open("testdata/golistdependenciesjsonreplace.out")
	if err != nil {
		t.Error(err)
	}

	deps, err := GoListAgnostic(goListFile, DefaultMaxStdInBytes)
	if err != nil {
		t.Error(err)
	}
	if len(deps.Projects) != 1 {
		t.Errorf("Unsuccessfully parsed go list -deps -json ./... output, 1 dependency expected, but %d encountered", len(deps.Projects))
	}
	if deps.Projects[0].Version != "v1.0.1-vault-3" {
		t.Errorf("Unexpected version: %s", deps.Projects[0].Version)
	}
}

func TestGoListDepsJsonReplacePath(t *testing.T) {
	goListFile, err := os.Open("testdata/golistdependenciesjsonreplacepath.out")
	if err != nil {
		t.Error(err)
	}

	deps, err := GoListAgnostic(goListFile, DefaultMaxStdInBytes)
	if err != nil {
		t.Error(err)
	}
	if len(deps.Projects) != 1 {
		t.Errorf("Unsuccessfully parsed go list -deps -json ./... output, 1 dependency expected, but %d encountered", len(deps.Projects))
	}
	if deps.Projects[0].Name != "github.com/golang-jwt/jwt/v4" {
		t.Errorf("Unexpected name: %s", deps.Projects[0].Name)
	}
	if deps.Projects[0].Version != "v4.1.0" {
		t.Errorf("Unexpected version: %s", deps.Projects[0].Version)
	}
}

func TestGoListAgnostic(t *testing.T) {
	goListFile, err := os.Open("testdata/golist.out")
	if err != nil {
		t.Error(err)
	}

	deps, err := GoListAgnostic(goListFile, DefaultMaxStdInBytes)
	if err != nil {
		t.Error(err)
	}
	if len(deps.Projects) != 48 {
		t.Errorf("Unsuccessfully parsed go list -m all output, 48 dependencies were expected, but %d encountered", len(deps.Projects))
	}
}

func TestGoListJsonReplace(t *testing.T) {
	goListJSONReplaceFile, err := os.Open("testdata/golistjsonreplace.out")
	if err != nil {
		t.Error(err)
	}

	deps, err := GoListAgnostic(goListJSONReplaceFile, DefaultMaxStdInBytes)
	if err != nil {
		t.Error(err)
	}
	if len(deps.Projects) != 134 {
		t.Errorf("Unsuccessfully parsed go list -m all output, 134 dependencies were expected, but %d encountered", len(deps.Projects))
	}

	if deps.Projects[0].Version != "v1.4.2" {
		t.Errorf("Version expected to be v1.4.2, but encountered %s", deps.Projects[0].Version)
	}
}

func TestGoListJsonReplacePath(t *testing.T) {
	goListJSONReplaceFile, err := os.Open("testdata/golistjsonreplacepath.out")
	if err != nil {
		t.Error(err)
	}

	deps, err := GoListAgnostic(goListJSONReplaceFile, DefaultMaxStdInBytes)
	if err != nil {
		t.Error(err)
	}
	if len(deps.Projects) != 1 {
		t.Errorf("1 expected, but %d encountered", len(deps.Projects))
	}

	if deps.Projects[0].Name != "github.com/golang-jwt/jwt/v4" {
		t.Errorf("Name encountered %s", deps.Projects[0].Name)
	}
	if deps.Projects[0].Version != "v4.1.0" {
		t.Errorf("Version encountered %s", deps.Projects[0].Version)
	}
}

func TestGoListReplace(t *testing.T) {
	goListReplaceFile, err := os.Open("testdata/golistreplace.out")
	if err != nil {
		t.Error(err)
	}

	deps, err := GoListAgnostic(goListReplaceFile, DefaultMaxStdInBytes)
	if err != nil {
		t.Error(err)
	}
	if len(deps.Projects) != 1 {
		t.Errorf("Unsuccessfully parsed go list -m all output, 1 dependency was expected, but %d encountered", len(deps.Projects))
	}
	if deps.Projects[0].Version != "v1.4.2" {
		t.Errorf("Version expected to be v1.4.2, but encountered %s", deps.Projects[0].Version)
	}
}

func TestGoListAllWithSelfReference(t *testing.T) {
	goListSelfReferenceOutput, err := os.Open("testdata/self-reference.out")
	if err != nil {
		t.Error(err)
	}
	scanner := bufio.NewScanner(goListSelfReferenceOutput)

	deps, err := GoList(scanner)
	if err != nil {
		t.Error(err)
	}

	if len(deps.Projects) != 517 {
		t.Error(deps)
	}

	_, err = findProject(deps, "github.com/ory/kratos-client-go")
	if err == nil {
		t.Error("Project with name github.com/ory/kratos-client-go should be ignored b/c it references a submodule")
	}

	_, err = findProject(deps, "github.com/ory/kratos/corp")
	if err == nil {
		t.Error("Project with name github.com/ory/kratos/corp should be ignored b/c it references a submodule")
	}
}

func TestGoListAll(t *testing.T) {
	goListMAllOutput := `github.com/sonatype-nexus-community/nancy
github.com/AndreasBriese/bbloom v0.0.0-20180913140656-343706a395b7
github.com/BurntSushi/toml v0.3.1
github.com/davecgh/go-spew v1.1.0
github.com/dgraph-io/badger v1.5.5-0.20181004181505-439fd464b155
github.com/dgryski/go-farm v0.0.0-20180109070241-2de33835d102
github.com/dustin/go-humanize v1.0.0
github.com/golang/protobuf v1.2.0
github.com/logrusorgru/aurora v0.0.0-20181002194514-a7b3b318ed4e
github.com/pkg/errors v0.8.0
github.com/pmezard/go-difflib v1.0.0
github.com/shopspring/decimal v0.0.0-20180709203117-cd690d0c9e24
github.com/stretchr/objx v0.1.0
github.com/stretchr/testify v1.3.0
golang.org/x/net v0.0.0-20181220203305-927f97764cc3
golang.org/x/sync v0.0.0-20181221193216-37e7f081c4d4
golang.org/x/sys v0.0.0-20181228144115-9a3f9b0469bb`
	scanner := bufio.NewScanner(strings.NewReader(goListMAllOutput))

	deps, err := GoList(scanner)
	if err != nil {
		t.Error(err)
	}

	if len(deps.Projects) != 16 {
		t.Error(deps)
	}
}

func TestGoListAgnosticRejectsOversizedInput(t *testing.T) {
	// Generate input slightly over an explicit small cap to keep the test fast.
	const maxBytes = 1024
	oversized := bytes.Repeat([]byte("x"), maxBytes+1)
	_, err := GoListAgnostic(bytes.NewReader(oversized), maxBytes)
	if err == nil {
		t.Error("Expected an error for oversized stdin input, but got nil")
	}
	if err != nil && !strings.Contains(err.Error(), "exceeded") {
		t.Errorf("Expected error message to contain 'exceeded', but got: %s", err.Error())
	}
}

func TestGoListAgnosticDefaultsToDefaultMaxWhenNonPositive(t *testing.T) {
	// A value <= 0 should fall back to the default.
	// Use 2 KB of input with a max of 0 — this proves the fallback accepts input under the default cap.
	input := bytes.Repeat([]byte("x"), 2*1024)
	_, err := GoListAgnostic(bytes.NewReader(input), 0)
	if err != nil {
		t.Errorf("Expected input under the default cap to be accepted, but got error: %s", err.Error())
	}
}

func TestGoListAgnosticHonorsConfigurableLimit(t *testing.T) {
	// 2 KB input exceeds a 1 KB cap but fits under a 4 KB cap.
	input := bytes.Repeat([]byte("x"), 2*1024)

	_, err := GoListAgnostic(bytes.NewReader(input), 1024)
	if err == nil {
		t.Error("Expected error when input exceeds configured limit, but got nil")
	}

	_, err = GoListAgnostic(bytes.NewReader(input), 4*1024)
	if err != nil {
		t.Errorf("Expected input under the configured cap to be accepted, but got error: %s", err.Error())
	}
}

func TestGoListAgnosticParsesUpdateMarkers(t *testing.T) {
	goListOutput := `example.com/demo
github.com/golang/protobuf v1.5.0 [v1.5.4] (deprecated)
github.com/google/go-cmp v0.5.5 [v0.7.0]
golang.org/x/xerrors v0.0.0-20191204190536-9bdfabe68543 [v0.0.0-20240903120638-7835f813f4da]
google.golang.org/protobuf v1.26.0-rc.1 [v1.36.12]
example.com/retracted v1.2.3 (retracted) [v1.3.0]
example.com/retracted-deprecated v2.0.0 (retracted) [v2.1.0] (deprecated)`

	deps, err := GoListAgnostic(strings.NewReader(goListOutput), DefaultMaxStdInBytes)
	if err != nil {
		t.Fatal(err)
	}

	expected := []types.Projects{
		{Name: "github.com/golang/protobuf", Version: "v1.5.0"},
		{Name: "github.com/google/go-cmp", Version: "v0.5.5"},
		{Name: "golang.org/x/xerrors", Version: "v0.0.0-20191204190536-9bdfabe68543"},
		{Name: "google.golang.org/protobuf", Version: "v1.26.0-rc.1"},
		{Name: "example.com/retracted", Version: "v1.2.3"},
		{Name: "example.com/retracted-deprecated", Version: "v2.0.0"},
	}
	if len(deps.Projects) != len(expected) {
		t.Fatalf("Expected %d dependencies, got %d", len(expected), len(deps.Projects))
	}
	for i, want := range expected {
		if got := deps.Projects[i]; got != want {
			t.Errorf("Dependency %d = %+v, want %+v", i, got, want)
		}
	}
}

func findProject(deps types.ProjectList, name string) (types.Projects, error) {
	for _, s := range deps.Projects {
		if s.Name == name {
			return s, nil
		}
	}
	return types.Projects{}, errors.New("Could not find project with name : " + name)
}
