// Package export — адаптеры выгрузки csv, json
package export

import (
	"dz2/internal/application"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// writeAtomic пишет во временный файл рядом с целевым и переименовывает его в конце
func writeAtomic(path string, write func(io.Writer) error) (err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".pos-export-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			_ = os.Remove(tmpName)
		}
	}()
	_ = tmp.Chmod(0o644)

	if err = write(tmp); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// CSVExporter реализует application.FinalGradeExporter
type CSVExporter struct{}

func (CSVExporter) GetFormat() string { return "csv" }

func (CSVExporter) Export(grades []application.FinalGradeDTO, path string) error {
	return writeAtomic(path, func(out io.Writer) error {
		// Excel правильно открыл кириллицу
		if _, err := io.WriteString(out, "\uFEFF"); err != nil {
			return err
		}
		w := csv.NewWriter(out)
		header := []string{"student_id", "student", "percent", "grade_10", "graded", "total_criteria"}
		if err := w.Write(header); err != nil {
			return err
		}
		for _, g := range grades {
			row := []string{
				g.StudentID,
				g.StudentName,
				fmt.Sprintf("%.2f", g.Percent),
				fmt.Sprintf("%.2f", g.OutOfTen),
				fmt.Sprint(g.Graded),
				fmt.Sprint(g.Total),
			}
			if err := w.Write(row); err != nil {
				return err
			}
		}
		w.Flush()
		return w.Error()
	})
}

// JSONExporter реализует application.FinalGradeExporter
type JSONExporter struct{}

func (JSONExporter) GetFormat() string { return "json" }

type jsonBreakdown struct {
	CriterionID string  "json:\"criterion_id\""
	Criterion   string  "json:\"criterion\""
	Graded      bool    "json:\"graded\""
	Score       float64 "json:\"score\""
	MaxScore    float64 "json:\"max_score\""
	Weight      float64 "json:\"weight\""
}

type jsonGrade struct {
	StudentID string          "json:\"student_id\""
	Student   string          "json:\"student\""
	Percent   float64         "json:\"percent\""
	Grade10   float64         "json:\"grade_10\""
	Graded    int             "json:\"graded\""
	Total     int             "json:\"total_criteria\""
	Breakdown []jsonBreakdown "json:\"breakdown\""
}

func (JSONExporter) Export(grades []application.FinalGradeDTO, path string) error {
	out := make([]jsonGrade, 0, len(grades))
	for _, g := range grades {
		jg := jsonGrade{
			StudentID: g.StudentID, Student: g.StudentName,
			Percent: g.Percent, Grade10: g.OutOfTen,
			Graded: g.Graded, Total: g.Total,
		}
		for _, b := range g.Breakdown {
			jg.Breakdown = append(jg.Breakdown, jsonBreakdown{
				CriterionID: b.CriterionID, Criterion: b.CriterionName,
				Graded: b.Graded, Score: b.Score, MaxScore: b.MaxScore, Weight: b.Weight,
			})
		}
		out = append(out, jg)
	}
	return writeAtomic(path, func(w io.Writer) error {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	})
}
