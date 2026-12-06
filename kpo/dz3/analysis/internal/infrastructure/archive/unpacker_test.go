package archive_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"strings"
	"testing"

	"dz3/analysis/internal/domain"
	"dz3/analysis/internal/infrastructure/archive"
)

func makeZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	if _, err := writer.Create("dz/"); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		w, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(content))
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeTarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	writer := tar.NewWriter(gz)
	_ = writer.WriteHeader(&tar.Header{Name: "dz/", Typeflag: tar.TypeDir, Mode: 0o755})
	_ = writer.WriteHeader(&tar.Header{Name: "dz/link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"})
	for name, content := range files {
		_ = writer.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(content))})
		_, _ = writer.Write([]byte(content))
	}
	_ = writer.Close()
	_ = gz.Close()
	return buf.Bytes()
}

func paths(tree domain.SourceTree) map[string]string {
	result := make(map[string]string)
	for _, f := range tree.GetFiles() {
		result[f.GetPath()] = string(f.GetContent())
	}
	return result
}

func TestUnpackFormats(t *testing.T) {
	files := map[string]string{"dz/go.mod": "module x", "dz/main.go": "package main"}
	unpacker := archive.NewUnpacker(archive.DefaultLimits())
	tests := []struct {
		name    string
		file    string
		content []byte
		want    map[string]string
	}{
		{name: "zip", file: "dz.zip", content: makeZip(t, files), want: files},
		{name: "tar.gz", file: "dz.tar.gz", content: makeTarGz(t, files), want: files},
		{name: "одиночный файл", file: "main.py", content: []byte("print(1)"), want: map[string]string{"main.py": "print(1)"}},
		{name: "расширение в верхнем регистре", file: "DZ.ZIP", content: makeZip(t, files), want: files},
		{name: "tgz", file: "dz.tgz", content: makeTarGz(t, files), want: files},
		{name: "zip без расширения — одиночный файл", file: "работа", content: []byte("PK"), want: map[string]string{"работа": "PK"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := unpacker.Unpack(tc.file, tc.content)
			if err != nil {
				t.Fatalf("Unpack: %v", err)
			}
			got := paths(tree)
			if len(got) != len(tc.want) {
				t.Fatalf("файлы %v, ожидались %v", got, tc.want)
			}
			for path, content := range tc.want {
				if got[path] != content {
					t.Errorf("%s: %q, ожидалось %q", path, got[path], content)
				}
			}
		})
	}
}

func TestUnpackErrors(t *testing.T) {
	small := archive.Limits{MaxFiles: 2, MaxFileBytes: 10, MaxTotalBytes: 15}
	tests := []struct {
		name    string
		file    string
		content []byte
		wantErr error
	}{
		{name: "битый zip", file: "dz.zip", content: []byte("PK\x03\x04мусор"), wantErr: domain.ErrUnreadableArchive},
		{name: "битый gzip", file: "dz.tar.gz", content: []byte{0x1f, 0x8b, 0x00}, wantErr: domain.ErrUnreadableArchive},
		{name: "gzip без tar внутри", file: "a.tar.gz", content: gzipOf(t, "просто текст, не tar"), wantErr: domain.ErrUnreadableArchive},
		{name: "rar", file: "dz.rar", content: []byte("что угодно"), wantErr: domain.ErrUnsupportedArchive},
		{name: "7z", file: "dz.7z", content: []byte("7z\xbc\xaf\x27\x1c"), wantErr: domain.ErrUnsupportedArchive},
		{name: "назван .zip, но не архив", file: "ДЗ_финал.zip", content: []byte("hello"), wantErr: domain.ErrUnreadableArchive},
		{name: "много файлов", file: "dz.zip", content: makeZip(t, map[string]string{"a": "1", "b": "2", "c": "3"}), wantErr: domain.ErrArchiveTooLarge},
		{name: "большой файл", file: "dz.zip", content: makeZip(t, map[string]string{"a": strings.Repeat("x", 11)}), wantErr: domain.ErrArchiveTooLarge},
		{name: "большой суммарно", file: "dz.tar.gz", content: makeTarGz(t, map[string]string{"a": strings.Repeat("x", 9), "b": strings.Repeat("y", 9)}), wantErr: domain.ErrArchiveTooLarge},
	}
	unpacker := archive.NewUnpacker(small)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := unpacker.Unpack(tc.file, tc.content); !errors.Is(err, tc.wantErr) {
				t.Errorf("ошибка %v, ожидалась %v", err, tc.wantErr)
			}
		})
	}
}

func TestUnpackEmptyZip(t *testing.T) {
	tree, err := archive.NewUnpacker(archive.DefaultLimits()).Unpack("empty.zip", makeZip(t, nil))
	if err != nil || tree.Len() != 0 {
		t.Errorf("пустой zip: %d файлов, ошибка %v; ожидалось 0 файлов без ошибки", tree.Len(), err)
	}
}

func gzipOf(t *testing.T, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, _ = gz.Write([]byte(content))
	_ = gz.Close()
	return buf.Bytes()
}
