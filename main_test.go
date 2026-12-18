package main

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestLibraryWorkflow(t *testing.T) {
	cmd := exec.Command("go", "run", ".")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stdin.Close(); cmd.Process.Kill(); cmd.Wait() })
	reader := bufio.NewReader(stdout)
	readUntil := func(marker string) string {
		t.Helper()
		var output strings.Builder
		for !strings.HasSuffix(output.String(), marker) {
			b, err := reader.ReadByte()
			if err != nil {
				t.Fatalf("waiting for %q: %v; output: %s", marker, err, output.String())
			}
			output.WriteByte(b)
		}
		return output.String()
	}
	send := func(s string) {
		t.Helper()
		if _, err := io.WriteString(stdin, s); err != nil {
			t.Fatal(err)
		}
	}
	readUntil("👉 Chon chuc nang: ")
	send("1\nGo Book\nAuthor\n")
	readUntil("Da them sach. Ma sach: ")
	bookID := strings.TrimSpace(readUntil("\n"))
	if _, err := uuid.Parse(bookID); err != nil {
		t.Fatalf("invalid book UUID %q: %v", bookID, err)
	}
	send("\n3\nAn\n")
	readUntil("Da them nguoi muon. Ma nguoi muon: ")
	borrowerID := strings.TrimSpace(readUntil("\n"))
	if _, err := uuid.Parse(borrowerID); err != nil {
		t.Fatalf("invalid borrower UUID %q: %v", borrowerID, err)
	}
	if bookID == borrowerID {
		t.Fatal("book and borrower UUIDs match")
	}
	send(fmt.Sprintf("\n5\nmissing\n%s\n\n5\n%s\nmissing\n\n5\n%s\n%s\n\n5\n%s\n%s\n\n6\n\n7\n%s\n\n8\ngo book\n\n6\n\n5\n%s\n%s\n\n6\n\n9\n", borrowerID, bookID, bookID, borrowerID, bookID, borrowerID, bookID, bookID, borrowerID))
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"khong tim thay sach missing", "khong tim thay nguoi muon missing", "Da muon sach.", "sach " + bookID + " da duoc muon", "Dang muon", "Da tra sach.", bookID + " | Go Book | Author | San sang", "Da tra", "Tam biet!"} {
		if !strings.Contains(string(output), want) {
			t.Errorf("output missing %q", want)
		}
	}
	if strings.Count(string(output), "Da muon sach.") != 2 {
		t.Error("expected book to be borrowed again after return")
	}
	if !regexp.MustCompile(`Ngay muon: \d{2}/\d{2}/\d{4} \d{2}:\d{2}:\d{2} \| Ngay tra: Chua tra`).Match(output) ||
		!regexp.MustCompile(`Ngay muon: \d{2}/\d{2}/\d{4} \d{2}:\d{2}:\d{2} \| Ngay tra: \d{2}/\d{2}/\d{4} \d{2}:\d{2}:\d{2}`).Match(output) {
		t.Error("expected borrow history to show borrow and return times")
	}
	ids := make(map[string]bool)
	for _, match := range regexp.MustCompile(`Luot muon ([0-9a-f-]+) \|`).FindAllStringSubmatch(string(output), -1) {
		if _, err := uuid.Parse(match[1]); err != nil {
			t.Errorf("invalid loan UUID %q: %v", match[1], err)
		}
		ids[match[1]] = true
	}
	if len(ids) != 2 {
		t.Errorf("expected two distinct loan UUIDs, got %d", len(ids))
	}
}
