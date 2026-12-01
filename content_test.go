package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestContentWriteHeader1(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:  "prop",
				bases: "ATat",
			},
		},
	}
	out := bytes.NewBuffer(make([]byte, 0))
	desiredResult := "record\tATat_prop\n"

	err := c.writeHeader(out)
	if err != nil {
		t.Error(err)
	}

	if out.String() != desiredResult {
		fmt.Print(out.String())
		t.Fail()
	}
}

func TestContentWriteHeader2(t *testing.T) {
	c := content{
		perFile:           true,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:  "prop",
				bases: "ATat",
			},
		},
	}
	out := bytes.NewBuffer(make([]byte, 0))
	desiredResult := "file\tATat_prop\n"

	err := c.writeHeader(out)
	if err != nil {
		t.Error(err)
	}

	if out.String() != desiredResult {
		fmt.Print(out.String())
		t.Fail()
	}
}

func TestContentWriteHeader3(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:  "count",
				bases: "ATat",
			},
		},
	}
	out := bytes.NewBuffer(make([]byte, 0))
	desiredResult := "record\tATat_count\n"

	err := c.writeHeader(out)
	if err != nil {
		t.Error(err)
	}

	if out.String() != desiredResult {
		fmt.Print(out.String())
		t.Fail()
	}
}

func TestContentWriteHeader4(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: false,
		writeFileNames:    true,
		patterns: []pattern{
			{
				stat:  "count",
				bases: "ATat",
			},
		}}
	out := bytes.NewBuffer(make([]byte, 0))
	desiredResult := "file\trecord\tATat_count\n"

	err := c.writeHeader(out)
	if err != nil {
		t.Error(err)
	}

	if out.String() != desiredResult {
		fmt.Print(out.String())
		t.Fail()
	}
}

func TestContentWriteHeader5(t *testing.T) {
	c := content{
		perFile:           true,
		writeDescriptions: false,
		writeFileNames:    true,
		patterns: []pattern{
			{
				stat:  "prop",
				bases: "ATat",
			},
			{
				stat:  "count",
				bases: "ATat",
			},
		}}
	out := bytes.NewBuffer(make([]byte, 0))
	desiredResult := "file\tATat_prop\tATat_count\n"

	err := c.writeHeader(out)
	if err != nil {
		t.Error(err)
	}

	if out.String() != desiredResult {
		fmt.Print(out.String())
		t.Fail()
	}
}

func TestContentWriteHeader6(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:    "prop",
				bases:   "ATat",
				inverse: true,
			},
			{
				stat:    "count",
				bases:   "ATat",
				inverse: true,
			},
		}}
	out := bytes.NewBuffer(make([]byte, 0))
	desiredResult := "record\t!ATat_prop\t!ATat_count\n"

	err := c.writeHeader(out)
	if err != nil {
		t.Error(err)
	}

	if out.String() != desiredResult {
		fmt.Print(out.String())
		t.Fail()
	}
}

func TestContentWriteHeader7(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:         "prop",
				bases:        "ATat",
				headerPrefix: "ATcontent",
			},
			{
				stat:  "count",
				bases: "ATat",
			},
		}}

	expected := "record\tATcontent_prop\tATat_count\n"
	output := bytes.NewBuffer(make([]byte, 0))
	err := c.writeHeader(output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentWriteHeaderExclude(t *testing.T) {
	c := content{
		perFile: false,
		patterns: []pattern{
			{stat: "prop", bases: "GCgc", exclude: "Nn-"},
			{stat: "prop", bases: "GCgc", inverse: true, exclude: "Nn-"},
			{stat: "count", bases: "GCgc", exclude: "Nn-"},
			{stat: "prop", headerPrefix: "ambig", bases: "RYrr", exclude: "Nn-"},
		},
	}
	out := bytes.NewBuffer(make([]byte, 0))
	// the excluded bases change only proportions, so a count's header doesn't mention them
	desiredResult := "record\tGCgc_minusNn-_prop\t!GCgc_minusNn-_prop\tGCgc_count\tambig_minusNn-_prop\n"

	err := c.writeHeader(out)
	if err != nil {
		t.Error(err)
	}

	if out.String() != desiredResult {
		t.Errorf("expected:\n %q, got:\n %q", desiredResult, out.String())
	}
}

func TestContentRecords1(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:  "prop",
				bases: "ATat",
			},
		},
	}
	fastaFile := []byte(`>Seq1
ATGATG
>Seq2
ATTAT-
`)
	reader := NewReader(bytes.NewReader(fastaFile))

	expected := `Seq1	0.666667
Seq2	0.833333
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("stdin", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentRecords2(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:  "prop",
				bases: "GCgc",
			},
		},
	}
	fastaFile := []byte(`>Seq1
ATGATG
>Seq2
ATTAT-
`)
	reader := NewReader(bytes.NewReader(fastaFile))
	expected := `Seq1	0.333333
Seq2	0.000000
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("stdin", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentRecords3(t *testing.T) {
	c := content{
		perFile:           true,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:  "prop",
				bases: "ATat",
			},
		},
	}
	fastaFile := []byte(`>Seq1
ATGATG
>Seq2
ATTAT-
`)
	reader := NewReader(bytes.NewReader(fastaFile))
	expected := `stdin	0.750000
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("stdin", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentRecords4(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:  "count",
				bases: "ATat",
			},
		},
	}
	fastaFile := []byte(`>Seq1
ATGATG
>Seq2
ATTAT-
`)
	reader := NewReader(bytes.NewReader(fastaFile))
	expected := `Seq1	4
Seq2	5
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("stdin", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentRecords5(t *testing.T) {
	c := content{
		perFile:           true,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:  "count",
				bases: "ATat",
			},
		},
	}
	fastaFile := []byte(`>Seq1
ATGATG
>Seq2
ATTAT-
`)
	reader := NewReader(bytes.NewReader(fastaFile))
	expected := `stdin	9
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("stdin", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentRecords6(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: false,
		writeFileNames:    true,
		patterns: []pattern{
			{
				stat:  "count",
				bases: "ATat",
			},
		}}
	fastaFile := []byte(`>Seq1
ATGATG
>Seq2
ATTAT-
`)
	reader := NewReader(bytes.NewReader(fastaFile))
	expected := `my.fasta	Seq1	4
my.fasta	Seq2	5
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("/path/to/my.fasta", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentRecords7(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: true,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:  "count",
				bases: "ATat",
			},
		},
	}
	fastaFile := []byte(`>Seq1 Homo_sapiens
ATGATG
>Seq2 Danio_rerio
ATTAT-
`)
	reader := NewReader(bytes.NewReader(fastaFile))
	expected := `Seq1 Homo_sapiens	4
Seq2 Danio_rerio	5
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("/path/to/my.fasta", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentRecords8(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: true,
		writeFileNames:    true,
		patterns: []pattern{
			{
				stat:  "count",
				bases: "ATatGCgc",
			},
		}}
	fastaFile := []byte(`>Seq1 Homo_sapiens
ATGATG
>Seq2 Danio_rerio
ATTAT-
`)
	reader := NewReader(bytes.NewReader(fastaFile))
	expected := `my.fasta	Seq1 Homo_sapiens	6
my.fasta	Seq2 Danio_rerio	5
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("/path/to/my.fasta", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentRecords9(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:  "prop",
				bases: "ATatGCgc",
			},
			{
				stat:  "prop",
				bases: "GCgc",
			},
			{
				stat:  "count",
				bases: "GCgc",
			},
		},
	}
	fastaFile := []byte(`>Seq1 Homo_sapiens
ATGATG
>Seq2 Danio_rerio
ATTAT-
`)
	reader := NewReader(bytes.NewReader(fastaFile))
	expected := `Seq1	1.000000	0.333333	2
Seq2	0.833333	0.000000	0
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("/path/to/my.fasta", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentRecords10(t *testing.T) {
	c := content{
		perFile:           true,
		writeDescriptions: false,
		writeFileNames:    true,
		patterns: []pattern{
			{
				stat:  "count",
				bases: "ATatGCgc",
			},
		}}
	fastaFile := []byte(`>Seq1 Homo_sapiens
ATGATG
>Seq2 Danio_rerio
ATTAT-
`)
	reader := NewReader(bytes.NewReader(fastaFile))
	expected := `my.fasta	11
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("/path/to/my.fasta", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentRecords11(t *testing.T) {
	c := content{
		perFile:           false,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:    "prop",
				bases:   "GCgc",
				exclude: "Nn-",
			},
			{
				stat:    "prop",
				bases:   "GCgc",
				inverse: true,
				exclude: "Nn-",
			},
			{
				stat:    "count",
				bases:   "GCgc",
				inverse: true,
				exclude: "Nn-",
			},
		},
	}
	fastaFile := []byte(`>Seq1
GGNN
>Seq2
GA--
>Seq3
ACGT
`)
	reader := NewReader(bytes.NewReader(fastaFile))
	// proportions are of each record's own bases less the excluded ones; inverse counts are of all its bases
	expected := `Seq1	1.000000	0.000000	2
Seq2	0.500000	0.500000	3
Seq3	0.500000	0.500000	2
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("/path/to/my.fasta", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}

func TestContentRecords12(t *testing.T) {
	c := content{
		perFile:           true,
		writeDescriptions: false,
		writeFileNames:    false,
		patterns: []pattern{
			{
				stat:    "prop",
				bases:   "GCgc",
				exclude: "Nn-",
			},
			{
				stat:    "prop",
				bases:   "GCgc",
				inverse: true,
				exclude: "Nn-",
			},
			{
				stat:  "prop",
				bases: "GCgc",
			},
		},
	}
	fastaFile := []byte(`>Seq1
GGNN
>Seq2
GA--
>Seq3
ACGT
`)
	reader := NewReader(bytes.NewReader(fastaFile))
	// 5 GC of the 8 bases that are not N or -; 5 GC of all 12 bases
	expected := `my.fasta	0.625000	0.375000	0.416667
`
	output := bytes.NewBuffer(make([]byte, 0))

	err := contentRecords("/path/to/my.fasta", reader, c, output)
	if err != nil {
		t.Error(err)
	}

	if output.String() != expected {
		t.Errorf("expected:\n %s, got:\n %s", expected, output)
	}
}
