// Copyright Dokimasia B.V. 2026
// SPDX-License-Identifier: MIT

package baseline

import (
	"embed"
	"io/fs"

	"go.dokimi.dev/ergon/core/language"
	"go.dokimi.dev/ergon/core/option"
	"go.dokimi.dev/ergon/core/workflow"
)

// Name is the name of the producer of Go in the lock, and of its section of .ergon.yaml, which is
// the name of the language.
const Name = "go"

// uncached is the flag of go test that runs each test once and reads no result from the cache of go
// test, which the steps test, race and longtest pass at the baseline.
const uncached = "-count=1"

// templates are the templates of Go: the configuration of golangci-lint under managed/, and the
// fragments of the shared files under shared/.
//
//go:embed all:templates
var templates embed.FS

// Producer renders the files of Go: the configuration of golangci-lint, the configuration of
// GoReleaser of each module with a command, and the fragments of .editorconfig, .gitattributes,
// .gitignore and the Makefile. Its zero value is ready to use, and it is safe for concurrent use.
type Producer struct{}

var (
	_ language.Producer     = Producer{}
	_ language.Configurable = Producer{}
	_ language.Contributor  = Producer{}
	_ language.Placer       = Producer{}
)

// Templates returns the templates of Go: .golangci.yml under managed/, and the fragments of the
// shared files under shared/.
func (Producer) Templates() fs.FS {
	// templates has the directory templates, so Sub returns no error.
	sub, _ := fs.Sub(templates, "templates")
	return sub
}

// Options returns the section go at the baseline: the releases of golangci-lint, govulncheck,
// benchstat, dokimi-mutate-go, GoReleaser, cosign, syft, UPX and zig, every package of each module, the
// gate of lint, test, race and audit, the nightly jobs of fuzz for 120 minutes, bench for 45 and
// mutate for 60, the options of each step with the analyzers of go.dokimi.dev/lint, no other module
// plugin of golangci-lint, a new cache of golangci-lint every 7 days and go generate as the
// generators, no command and no tap, the release of setup-go, and a limit of 30 minutes for the job
// check-go on every runner and the version of go.work.
func (Producer) Options() language.Options {
	return &Options{
		Tools: Tools{
			GolangCILint:   "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0",
			Govulncheck:    "golang.org/x/vuln/cmd/govulncheck@v1.10.0",
			Benchstat:      "golang.org/x/perf/cmd/benchstat@v0.0.0-20261117185222-4febdb082b2c",
			DokimiMutateGo: "go.dokimi.dev/mutate/cmd/dokimi-mutate-go@v0.3.0",
			GoReleaser: GoReleaser{Binary: option.Binary{
				Version: "2.20.3",
				SHA256: map[option.Platform]string{
					option.LinuxAMD64:   "a36d5d7d07a5e538e052cef2a9f93f1cd4af493cf5a3712b9177c1ebe360f0e7",
					option.LinuxARM64:   "cfce0afc7bcc14447df211cc10c0012cfc395646070bcf23e840b16cbce6d204",
					option.DarwinAMD64:  "8c7ac7f542f3048b2bd87bb49e2f189174087296beee99aad132d58e49660973",
					option.DarwinARM64:  "c1423474ab35ab6d7669d87d403dc9ddebf6013a11d3de7309ba840765a19af1",
					option.WindowsAMD64: "ef69177888fd7f4048a101f3cca8cc62a56b05b246201798fca5214304ba693d",
					option.WindowsARM64: "77d4be0acc0ece90eb7a067c5b317824c2b99ad7f4636915af2b73f767230219",
				},
			}},
			Cosign: Cosign{Binary: option.Binary{
				Version: "3.1.4",
				SHA256: map[option.Platform]string{
					option.LinuxAMD64:   "424e2c97d0b45fd7a6b608a87f090f35633f4c23ece5f092d48bba11aaf4bbfa",
					option.LinuxARM64:   "ade83b7aac62e131cacfe96d958948b2150cc9efec46a570a2649b8e27dedad2",
					option.DarwinAMD64:  "9d1e4abe2b6be279ed0d2ff706fde1ccd738747c834e3e6d44039c238867334f",
					option.DarwinARM64:  "9f9b8cd557cf2e5b3df3373a00baa005a86b02391e3e06dd0ce37b3a1533d3a4",
					option.WindowsAMD64: "cbe953787074611f1334cbf37dc1cf953995bb8c45398eb4fc7bb781d29c1f2a",
				},
			}},
			Syft: Syft{Binary: option.Binary{
				Version: "1.57.2",
				SHA256: map[option.Platform]string{
					option.LinuxAMD64:   "ad92bd3ec1b94a3df01d4d0aec199afa9c42b72e86da436ff5f837914d32706b",
					option.LinuxARM64:   "8efe605309c98798e1ee0cffdcf8c05ca26819b4cd44c0b03650f1e963e9bdb6",
					option.DarwinAMD64:  "73c6100bc43fbcc1c99aed3428d859c6289c4076be7e296dde7e427324c15908",
					option.DarwinARM64:  "38afbcc03a9d9afac2d7572432fd2c435e051e03930582ea90f4710ffb515224",
					option.WindowsAMD64: "0a10e03ffd124c304fd7e7491262dba2e5f68eb12378b106d7525146675b2e3a",
					option.WindowsARM64: "7f3cace29c2a7d2478de834aaa42663b8dbf82c9e8abc6a0917b437584ea54e1",
				},
			}},
			UPX: UPX{Binary: option.Binary{
				Version: "5.3.0",
				SHA256: map[option.Platform]string{
					option.LinuxAMD64:   "79cea8a50b6fa102d10c7b79a419cd77dead3cc2d78661de2dc5e5815dc505c1",
					option.LinuxARM64:   "2a4afa860ac7aa6968f88df7841823746e5d00ba56affdf9342c2f5254fb776f",
					option.WindowsAMD64: "d127996c76615e431be810e9c8d2910dbe3dd400600c5c0c50276fc5a17a9705",
				},
			}},
			Zig: option.Zig{
				Version: "0.17.1",
				SHA256: map[option.Platform]string{
					option.LinuxAMD64:   "3581863e3cbcfd0fce0efc682ce7e9e93da96668a977791d356a26d2a7e9b17a",
					option.LinuxARM64:   "a1546d5646eb184437918d6635ca6b762a0e889eac09cef720ee7a1ed3fe7795",
					option.DarwinAMD64:  "9af07b20319fbd0c92ee46ad23e81d6a782b1aaea2cfb8dcbff35f1d2c7ddbb7",
					option.DarwinARM64:  "75f1bc7a1e9852f17ec9a0c1895f767c4ec56d46bc8a834920eece1d0359dd8d",
					option.WindowsAMD64: "b03f477a1943673e02aca0f570e8030dffd536ce1f45cbc4d3326ec31159562e",
					option.WindowsARM64: "4789895bdb1e312a2ea73b2a7c0a0cc8d2ab62ba6976e834a7c54cf443377c15",
				},
			},
		},
		Paths:   option.Paths{"./..."},
		Check:   option.Check{option.StepLint, option.StepTest, option.StepRace, option.StepAudit},
		Nightly: option.Nightly{option.StepFuzz: 120, option.StepBench: 45, option.StepMutate: 60},
		Lint: Lint{
			Analyzers:                 "go.dokimi.dev/lint/golangci@v0.3.0",
			Plugins:                   option.Plugins{},
			CacheInvalidationInterval: 7,
		},
		Test:     option.Run{Args: []string{uncached}},
		Race:     option.Run{Args: []string{uncached, "-p=1"}},
		LongTest: option.Run{Args: []string{uncached}},
		Fuzz:     option.Fuzz{Match: ".", Time: "30s", Args: []string{"-fuzzminimizetime=5s"}},
		Bench:    option.Bench{Match: ".", Time: "1s", Args: []string{"-benchmem"}, Skip: []string{}, Count: 6},
		Mutate:   option.Mutate{Timeout: "0s", Args: []string{}, Skip: []string{}, Workers: 1},
		Generate: option.Generate{Commands: [][]string{{"go", "generate"}}},
		Audit:    option.Run{Args: []string{}},
		Binaries: []Command{},
		Homebrew: Homebrew{Tap: ""},
		CI: option.MatrixCI[Actions]{
			Actions: Actions{SetupGo: workflow.Action{
				Uses:    "actions/setup-go",
				Commit:  "d8cbb8045d7f43706b9177cceb36c1f91a6644d5",
				Release: "v7.1.0",
			}},
			Runners:  option.Runners{},
			Versions: []string{},
			Steps:    []workflow.Step{},
			Timeout:  30,
		},
	}
}

// Contribution returns the part of Go of the workflows for o, as [Options.Contribution] states it,
// and for the options at the baseline when o is not the section go.
func (p Producer) Contribution(o language.Options) workflow.Contribution {
	opts, ok := o.(*Options)
	if !ok {
		opts, _ = p.Options().(*Options)
	}
	return opts.Contribution()
}
