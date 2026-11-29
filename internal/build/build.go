package build

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"promptgen/internal/harness"
	"promptgen/internal/render"
	"promptgen/internal/rules"
)

type Options struct {
	RulesDir    string
	BuildDir    string
	HarnessSpec string
	Include     string
	InlineLimit int
}

type Result struct {
	Harness   string
	Mode      string
	RuleCount int
	Bytes     int
	RootPath  string
}

func Run(options Options) ([]Result, error) {
	allRules, err := rules.LoadDir(options.RulesDir)
	if err != nil {
		return nil, err
	}
	selected, err := rules.Select(allRules, options.Include)
	if err != nil {
		return nil, err
	}
	adapters, err := harness.Resolve(options.HarnessSpec)
	if err != nil {
		return nil, err
	}
	packages := make([]render.Package, 0, len(adapters))
	for _, adapter := range adapters {
		pkg, err := render.Compose(
			adapter,
			selected,
			options.InlineLimit,
		)
		if err != nil {
			return nil, err
		}
		packages = append(packages, pkg)
	}
	if err := writePackages(options.BuildDir, packages); err != nil {
		return nil, err
	}
	return makeResults(options.BuildDir, packages), nil
}

func writePackages(buildDir string, packages []render.Package) error {
	absoluteBuild, err := filepath.Abs(buildDir)
	if err != nil {
		return fmt.Errorf("resolve build directory: %w", err)
	}
	if err := os.MkdirAll(absoluteBuild, 0o755); err != nil {
		return fmt.Errorf("create build directory: %w", err)
	}
	for _, pkg := range packages {
		if err := writePackage(absoluteBuild, pkg); err != nil {
			return err
		}
	}
	return nil
}

func writePackage(buildDir string, pkg render.Package) error {
	staging, err := os.MkdirTemp(
		buildDir,
		"."+pkg.Harness+"-staging-",
	)
	if err != nil {
		return fmt.Errorf("%s: create staging directory: %w", pkg.Harness, err)
	}
	keepStaging := false
	defer func() {
		if !keepStaging {
			_ = os.RemoveAll(staging)
		}
	}()
	if err := writePackageFiles(staging, pkg); err != nil {
		return err
	}
	target := filepath.Join(buildDir, pkg.Harness)
	if filepath.Dir(target) != buildDir {
		return fmt.Errorf("%s: invalid output path", pkg.Harness)
	}
	if err := os.RemoveAll(target); err != nil {
		return fmt.Errorf("%s: remove previous output: %w", pkg.Harness, err)
	}
	if err := os.Rename(staging, target); err != nil {
		return fmt.Errorf("%s: install output: %w", pkg.Harness, err)
	}
	keepStaging = true
	return nil
}

func writePackageFiles(dir string, pkg render.Package) error {
	rootPath := filepath.Join(dir, pkg.RootName)
	if err := os.WriteFile(rootPath, pkg.Root, 0o644); err != nil {
		return fmt.Errorf("%s: write root prompt: %w", pkg.Harness, err)
	}
	if len(pkg.RuleFiles) == 0 {
		return nil
	}
	rulesDir := filepath.Join(dir, "rules")
	if err := os.MkdirAll(rulesDir, 0o755); err != nil {
		return fmt.Errorf("%s: create rules directory: %w", pkg.Harness, err)
	}
	names := make([]string, 0, len(pkg.RuleFiles))
	for name := range pkg.RuleFiles {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		path := filepath.Join(rulesDir, name)
		if err := os.WriteFile(path, pkg.RuleFiles[name], 0o644); err != nil {
			return fmt.Errorf("%s: write rule file: %w", pkg.Harness, err)
		}
	}
	return nil
}

func makeResults(
	buildDir string,
	packages []render.Package,
) []Result {
	results := make([]Result, 0, len(packages))
	for _, pkg := range packages {
		results = append(results, Result{
			Harness:   pkg.Harness,
			Mode:      pkg.Mode,
			RuleCount: pkg.RuleCount,
			Bytes:     len(pkg.Root),
			RootPath: filepath.Join(
				buildDir,
				pkg.Harness,
				pkg.RootName,
			),
		})
	}
	return results
}
