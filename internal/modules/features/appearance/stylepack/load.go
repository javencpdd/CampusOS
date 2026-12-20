package stylepack

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func LoadDir(root string) (*Package, ValidationResult) {
	return loadDir(root, false)
}

// LoadDirStrict validates a package for a new import, re-selection or publish.
// It rejects legacy packages that do not yet meet the delivery contract.
func LoadDirStrict(root string) (*Package, ValidationResult) {
	return loadDir(root, true)
}

func loadDir(root string, strictDelivery bool) (*Package, ValidationResult) {
	files := map[string][]byte{}
	var total int64
	var result ValidationResult
	directory, err := os.OpenRoot(root)
	if err != nil {
		result.addError("source style pack directory is unavailable")
		return nil, result.finish()
	}
	defer directory.Close()
	err = fs.WalkDir(directory.FS(), ".", func(rel string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			result.addError("source style pack entry cannot be read")
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			result.addError("source style pack must not contain symbolic links")
			return nil
		}
		if err := validateFilePath(rel); err != nil {
			result.addError(err.Error())
			return nil
		}
		if len(files) >= MaxFiles {
			result.addError(fmt.Sprintf("style pack must not contain more than %d files", MaxFiles))
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			result.addError("source style pack entry cannot be inspected")
			return nil
		}
		if !info.Mode().IsRegular() {
			result.addError("source style pack entries must be regular files")
			return nil
		}
		if info.Size() > MaxFileBytes {
			result.addError(fmt.Sprintf("%s exceeds %d bytes", rel, MaxFileBytes))
			return nil
		}
		total += info.Size()
		if total > MaxPackageBytes {
			result.addError(fmt.Sprintf("style pack must not exceed %d bytes", MaxPackageBytes))
			return nil
		}
		file, err := directory.Open(rel)
		if err != nil {
			result.addError("source style pack entry cannot be opened")
			return nil
		}
		opened, statErr := file.Stat()
		if statErr != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
			_ = file.Close()
			result.addError("source style pack entry changed while reading")
			return nil
		}
		data, readErr := io.ReadAll(io.LimitReader(file, MaxFileBytes+1))
		after, afterErr := file.Stat()
		closeErr := file.Close()
		if readErr != nil || afterErr != nil || closeErr != nil || int64(len(data)) != info.Size() || !os.SameFile(info, after) || !info.ModTime().Equal(after.ModTime()) || info.Size() != after.Size() {
			result.addError("source style pack entry changed or cannot be read")
			return nil
		}
		files[rel] = data
		return nil
	})
	if err != nil {
		result.addError("source style pack directory cannot be read")
	}
	if len(result.Errors) > 0 {
		return nil, result.finish()
	}
	return buildPackage(files, strictDelivery)
}

func LoadZip(reader io.ReaderAt, size int64) (*Package, ValidationResult) {
	return loadZip(reader, size, false)
}

// LoadZipStrict is the mandatory validator for user supplied style packages.
func LoadZipStrict(reader io.ReaderAt, size int64) (*Package, ValidationResult) {
	return loadZip(reader, size, true)
}

func loadZip(reader io.ReaderAt, size int64, strictDelivery bool) (*Package, ValidationResult) {
	var result ValidationResult
	if size > MaxPackageBytes {
		result.addError(fmt.Sprintf("style pack zip must not exceed %d bytes", MaxPackageBytes))
		return nil, result.finish()
	}
	zr, err := zip.NewReader(reader, size)
	if err != nil {
		result.addError("zip cannot be read")
		return nil, result.finish()
	}
	if len(zr.File) > MaxFiles {
		result.addError(fmt.Sprintf("style pack must not contain more than %d files", MaxFiles))
		return nil, result.finish()
	}

	raw := map[string][]byte{}
	var total int64
	for _, file := range zr.File {
		if file.FileInfo().IsDir() {
			continue
		}
		name := strings.ReplaceAll(file.Name, "\\", "/")
		if err := validateFilePath(name); err != nil {
			result.addError(err.Error())
			continue
		}
		name = cleanPackPath(name)
		if file.UncompressedSize64 > MaxFileBytes {
			result.addError(fmt.Sprintf("%s exceeds %d bytes", name, MaxFileBytes))
			continue
		}
		total += int64(file.UncompressedSize64)
		if total > MaxPackageBytes {
			result.addError(fmt.Sprintf("style pack must not exceed %d bytes", MaxPackageBytes))
			continue
		}
		rc, err := file.Open()
		if err != nil {
			result.addError(err.Error())
			continue
		}
		data, err := io.ReadAll(io.LimitReader(rc, MaxFileBytes+1))
		_ = rc.Close()
		if err != nil {
			result.addError(err.Error())
			continue
		}
		raw[name] = data
	}
	if len(result.Errors) > 0 {
		return nil, result.finish()
	}
	return buildPackage(stripArchiveRoot(raw), strictDelivery)
}

func ListSourcePacks(pluginName string) ([]SourcePackInfo, error) {
	return listSourcePacks(SourceRoot(pluginName), false, nil)
}

// ListSourcePacksStrict marks legacy packages as non-applicable. It is used by
// selectors and import screens, while ListSourcePacks remains available to
// administrator migration tooling that needs to inspect legacy sources.
func ListSourcePacksStrict(pluginName string) ([]SourcePackInfo, error) {
	return NewSourceRepository(ResourceDir()).ListSourcePacksStrict(pluginName)
}

func (r SourceRepository) ListSourcePacksStrict(pluginName string) ([]SourcePackInfo, error) {
	return listSourcePacks(r.SourceRoot(pluginName), true, nil)
}

// SnapshotSourcePacksStrict captures catalog rows and the same loads' complete
// packages, including RawFiles. These are private facts, not a wire response.
func SnapshotSourcePacksStrict(pluginName string) ([]SourcePackInfo, map[string]*Package, error) {
	return NewSourceRepository(ResourceDir()).SnapshotSourcePacksStrict(pluginName)
}

func (r SourceRepository) SnapshotSourcePacksStrict(pluginName string) ([]SourcePackInfo, map[string]*Package, error) {
	packages := map[string]*Package{}
	items, err := listSourcePacks(r.SourceRoot(pluginName), true, packages)
	return items, packages, err
}

func listSourcePacks(root string, strictDelivery bool, packages map[string]*Package) ([]SourcePackInfo, error) {
	// On Windows, ReadDir on a regular file can be reported as not-exist.
	// Check the root type explicitly so a broken catalog never looks empty.
	info, err := os.Stat(root)
	if os.IsNotExist(err) {
		return []SourcePackInfo{}, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("source style pack root is not a directory")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return []SourcePackInfo{}, nil
		}
		return nil, err
	}

	items := make([]SourcePackInfo, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		fullPath := filepath.Join(root, name)
		item := SourcePackInfo{
			Name: name,
			Path: filepath.ToSlash(fullPath),
		}
		if !packNamePattern.MatchString(name) {
			validation := ValidationResult{
				Valid:  false,
				Errors: []string{"source style pack directory name must use lowercase letters, numbers and hyphens"},
			}
			item.Validation = validation.finish()
			items = append(items, item)
			continue
		}
		pack, validation := loadDir(fullPath, strictDelivery)
		if packages != nil {
			packages[name] = pack
		}
		if pack != nil {
			manifest := pack.Manifest
			item.Manifest = &manifest
			item.Target = manifest.Target
			item.Version = manifest.Version
			item.DisplayName = manifest.DisplayName
			item.Description = manifest.Description
			item.Previews = clonePreviewImages(manifest.PreviewImages)
			item.Checksum = packageChecksum(pack.RawFiles)
			if item.DisplayName == "" {
				item.DisplayName = manifest.Name
			}
		}
		item.Validation = validation
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func BuildFromFiles(textFiles map[string]string) (*Package, ValidationResult) {
	return buildFromFiles(textFiles, false)
}

// BuildFromFilesStrict validates generated or edited source content using the
// same rules as archive import and source selection.
func BuildFromFilesStrict(textFiles map[string]string) (*Package, ValidationResult) {
	return buildFromFiles(textFiles, true)
}

func buildFromFiles(textFiles map[string]string, strictDelivery bool) (*Package, ValidationResult) {
	files := make(map[string][]byte, len(textFiles))
	for name, content := range textFiles {
		files[name] = []byte(content)
	}
	return buildPackage(files, strictDelivery)
}

func ZipBundle(bundle FileBundle) ([]byte, error) {
	var buffer bytes.Buffer
	zw := zip.NewWriter(&buffer)
	names := make([]string, 0, len(bundle.Files))
	for name := range bundle.Files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := validateFilePath(name); err != nil {
			_ = zw.Close()
			return nil, err
		}
		writer, err := zw.Create(name)
		if err != nil {
			_ = zw.Close()
			return nil, err
		}
		if _, err := writer.Write([]byte(bundle.Files[name])); err != nil {
			_ = zw.Close()
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func buildPackage(files map[string][]byte, strictDelivery bool) (*Package, ValidationResult) {
	var result ValidationResult
	manifestData, ok := files["style.yaml"]
	if !ok {
		if manifestData, ok = files["style.yml"]; !ok {
			result.addError("style.yaml is required")
			return nil, result.finish()
		}
	}
	var manifest Manifest
	if err := yaml.Unmarshal(manifestData, &manifest); err != nil {
		result.addError("style.yaml cannot be parsed")
		return nil, result.finish()
	}
	manifest = NormalizeManifest(manifest)
	pkg := &Package{
		Manifest: manifest,
		RawFiles: map[string]string{},
	}
	for name, data := range files {
		pkg.RawFiles[name] = string(data)
		pkg.Files = append(pkg.Files, FileInfo{Path: name, Size: len(data), Type: fileType(name)})
	}
	sort.Slice(pkg.Files, func(i, j int) bool { return pkg.Files[i].Path < pkg.Files[j].Path })

	validateManifest(pkg, files, strictDelivery, &result)
	if result.Valid = len(result.Errors) == 0; !result.Valid {
		return pkg, result.finish()
	}
	pkg.HTML = strings.TrimSpace(string(files[manifest.Entry]))
	var cssParts []string
	for _, cssPath := range manifest.Styles {
		cssParts = append(cssParts, strings.TrimSpace(string(files[cssPath])))
	}
	pkg.CSS = strings.TrimSpace(strings.Join(cssParts, "\n\n"))
	if manifest.ConfigSchema != "" {
		_ = json.Unmarshal(files[manifest.ConfigSchema], &pkg.ConfigSchema)
	}
	if manifest.Effect != nil {
		pkg.EffectJS = strings.TrimSpace(string(files[manifest.Effect.Entry]))
	}
	return pkg, result.finish()
}
