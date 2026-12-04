package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"

	"github.com/biogo/hts/bgzf"
)

func TestRead(t *testing.T) {
	fastaData := []byte(
		`>seq1
ATGC
>seq2 something
ATG-ATG-
ATGCATGC
ATGC
>seq3
AT
`)
	fastaR := bytes.NewReader(fastaData)
	r := NewReader(fastaR)

	bc := [256]int64{}
	for _, b := range "ATGC" {
		bc[b]++
	}
	expected := Record{
		ID:          "seq1",
		Description: "seq1",
		Len:         4,
		BaseCounts:  bc,
	}

	record, err := r.ReadCalcBaseCounts()
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(record, expected) {
		fmt.Println(record)
		t.Errorf("problem in TestRead(seq1)")
	}

	bc = [256]int64{}
	for _, b := range "ATG-ATG-ATGCATGCATGC" {
		bc[b]++
	}
	expected = Record{
		ID:          "seq2",
		Description: "seq2 something",
		Len:         20,
		BaseCounts:  bc,
	}
	record, err = r.ReadCalcBaseCounts()
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(record, expected) {
		fmt.Println(record)
		t.Errorf("problem in TestRead(seq2)")
	}

	bc = [256]int64{}
	for _, b := range "AT" {
		bc[b]++
	}
	expected = Record{
		ID:          "seq3",
		Description: "seq3",
		Len:         2,
		BaseCounts:  bc,
	}
	record, err = r.ReadCalcBaseCounts()
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(record, expected) {
		fmt.Println(record)
		t.Errorf("problem in TestRead(seq3)")
	}

	expected = Record{}
	record, err = r.ReadCalcBaseCounts()
	if !errors.Is(err, io.EOF) {
		t.Error(err)
	}
	if !reflect.DeepEqual(record, expected) {
		fmt.Println(record)
		t.Errorf("problem in TestRead(last read)")
	}
}

func TestNewZReader(t *testing.T) {
	fastaData := []byte(">seq1 something\nATGC\nAT\n")

	var gz, bgz bytes.Buffer
	for _, w := range []io.WriteCloser{gzip.NewWriter(&gz), bgzf.NewWriter(&bgz, 1)} {
		if _, err := w.Write(fastaData); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
	}

	for _, test := range []struct {
		name    string
		data    []byte
		isBgzip bool
	}{
		{"gzip", gz.Bytes(), false},
		{"bgzip", bgz.Bytes(), true},
	} {
		if got := isBgzipped(bufio.NewReader(bytes.NewReader(test.data))); got != test.isBgzip {
			t.Errorf("%s: isBgzipped = %v", test.name, got)
		}
		r, err := NewZReader(bytes.NewReader(test.data))
		if err != nil {
			t.Errorf("%s: %v", test.name, err)
			continue
		}
		record, err := r.Read()
		if err != nil || record.ID != "seq1" || record.Len != 6 {
			t.Errorf("%s: got %s, length %d, error %v", test.name, record.ID, record.Len, err)
		}
		if _, err = r.Read(); err != io.EOF {
			t.Errorf("%s: expected io.EOF, got %v", test.name, err)
		}
	}

	// neither gzip nor bgzip
	if _, err := NewZReader(bytes.NewReader(fastaData)); !errors.Is(err, gzip.ErrHeader) {
		t.Errorf("plain text: expected gzip.ErrHeader, got %v", err)
	}
}
