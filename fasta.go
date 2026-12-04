package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"io"

	"github.com/biogo/hts/bgzf"
)

type Record struct {
	ID          string
	Description string
	Len         int64
	BaseCounts  [256]int64
}

var (
	errBadlyFormedFasta = errors.New("badly formed fasta")
)

type Reader struct {
	*bufio.Reader
	header []byte // the header line being read, reused for each record
}

// readerSize is the size of the buffer lines are read from: lines are examined where they sit in it, without
// being copied, so a larger buffer means fewer reads from the file and fewer long lines read in pieces
const readerSize = 1 << 20

func NewReader(f io.Reader) *Reader {
	return &Reader{Reader: bufio.NewReaderSize(f, readerSize)}
}

// NewZReader returns a Reader for gzip-compressed data. Bgzipped data is decompressed in parallel; ordinary gzip,
// which can't be, is decompressed with the standard library. It returns an error if the data is neither.
func NewZReader(f io.Reader) (*Reader, error) {
	br := bufio.NewReaderSize(f, readerSize)
	var (
		rz  io.Reader
		err error
	)
	if isBgzipped(br) {
		rz, err = bgzf.NewReader(br, 0)
	} else {
		rz, err = gzip.NewReader(br)
	}
	if err != nil {
		return nil, err
	}
	return &Reader{Reader: bufio.NewReaderSize(rz, readerSize)}, nil
}

// isBgzipped reports whether the data in br is bgzipped, without consuming any of it. Bgzip is gzip with each
// block's size in a "BC" subfield of the gzip header's extra field.
func isBgzipped(br *bufio.Reader) bool {
	const fixedLen = 12 // the fixed part of the header, and the 2-byte length of the extra field
	h, err := br.Peek(fixedLen)
	if err != nil || h[0] != 0x1f || h[1] != 0x8b || h[3]&4 == 0 {
		return false
	}
	h, err = br.Peek(fixedLen + int(h[10]) + int(h[11])<<8)
	return err == nil && bytes.Contains(h[fixedLen:], []byte("BC\x02\x00"))
}

func (r *Reader) Read() (Record, error) {
	return r.read(false)
}

func (r *Reader) ReadCalcBaseCounts() (Record, error) {
	return r.read(true)
}

// read reads one fasta record's info from the underlying reader. The final record is returned with error = nil,
// and the next call to read() returns an empty Record struct and error = io.EOF.
// Base content is optionally counted.
//
// Lines are examined where they sit in the bufio.Reader's buffer (ReadSlice), not copied: the sequence is only
// counted, never kept. A line longer than the buffer arrives in pieces (bufio.ErrBufferFull); a line's
// trailing "\n" or "\r\n" is not counted, even if the "\r" ends one piece and the "\n" starts the next.
func (r *Reader) read(calcBaseCounts bool) (Record, error) {

	var (
		record    Record
		bases     [256]int64
		seqLength int64
	)

	// the header, which must be there and must end in a newline: the file should never end on a header line
	header := r.header[:0]
	for {
		piece, err := r.ReadSlice('\n')
		header = append(header, piece...)
		if err == bufio.ErrBufferFull {
			continue
		}
		if err != nil {
			r.header = header
			if err == io.EOF && len(header) == 0 {
				return Record{}, io.EOF
			}
			return Record{}, err
		}
		break
	}
	r.header = header
	if header[0] != '>' {
		return Record{}, errBadlyFormedFasta
	}
	header = header[:len(header)-1]
	if len(header) > 0 && header[len(header)-1] == '\r' {
		header = header[:len(header)-1]
	}
	// split the header on whitespace
	fields := bytes.Fields(header[1:])
	// fasta ID
	record.ID = string(fields[0])
	// fasta description
	record.Description = string(header[1:])

	// the sequence lines, up to the next header or the end of the file
	count := func(b []byte) {
		if calcBaseCounts {
			for _, c := range b {
				bases[c]++
			}
		}
		seqLength += int64(len(b))
	}
	for {
		// peek at the next byte to see if we've reached the end of this record (or the file)
		peek, err := r.Peek(1)
		if err == io.EOF || (err == nil && peek[0] == '>') {
			break
		} else if err != nil {
			return Record{}, err
		}
		// one line, perhaps in pieces; a "\r" that ends a piece is held back until the next piece shows
		// whether it is the line's "\r\n"
		heldCR := false
		for {
			piece, err := r.ReadSlice('\n')
			if heldCR {
				if len(piece) > 0 && piece[0] == '\n' {
					break // the line ended "\r\n" across two pieces
				}
				count([]byte{'\r'})
				heldCR = false
			}
			if err == bufio.ErrBufferFull {
				if piece[len(piece)-1] == '\r' {
					piece, heldCR = piece[:len(piece)-1], true
				}
				count(piece)
				continue
			}
			if err != nil && err != io.EOF {
				return Record{}, err
			}
			// a final line without a newline gives io.EOF, which the next Peek sees
			if len(piece) > 0 && piece[len(piece)-1] == '\n' {
				piece = piece[:len(piece)-1]
				if len(piece) > 0 && piece[len(piece)-1] == '\r' {
					piece = piece[:len(piece)-1]
				}
			}
			count(piece)
			break
		}
	}

	record.Len = seqLength
	record.BaseCounts = bases

	return record, nil
}
