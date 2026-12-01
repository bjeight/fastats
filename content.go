package main

import (
	"errors"
	"io"
	"strconv"
	"strings"
)

type content struct {
	inputs            []string  // the list of files provided on the command line
	perFile           bool      // calculate stats per file
	writeDescriptions bool      // write record descriptions (else write record ids)
	writeFileNames    bool      // write a column with filename
	patterns          []pattern // arbitrary base content to apply the content functionality to
}

type pattern struct {
	stat         string // {prop, count} - proportions or counts
	bases        string // arbitrary base content to apply the content functionality to
	headerPrefix string // header prefix for the output column
	inverse      bool   // count bases that are NOT the given content
	exclude      string // arbitrary base content to exclude from the statistics
}

func (p *pattern) header() string {
	s := ""
	if p.inverse {
		s += "!"
	}
	if len(p.headerPrefix) == 0 {
		s += p.bases + "_"
	} else {
		s += p.headerPrefix + "_"
	}
	// the excluded bases change only proportions, so only their header says so
	if len(p.exclude) > 0 && p.stat == "prop" {
		s += "minus" + p.exclude + "_"
	}
	s += p.stat
	return s
}

func (args content) writeHeader(w io.Writer) error {
	if args.perFile || args.writeFileNames {
		_, err := w.Write([]byte("file"))
		if err != nil {
			return err
		}
	}
	if !args.perFile {
		if args.writeFileNames {
			_, err := w.Write([]byte("\t"))
			if err != nil {
				return err
			}
		}
		_, err := w.Write([]byte("record"))
		if err != nil {
			return err
		}
	}
	for _, p := range args.patterns {
		_, err := w.Write([]byte("\t" + p.header()))
		if err != nil {
			return err
		}
	}
	_, err := w.Write([]byte("\n"))
	if err != nil {
		return err
	}

	return nil
}

func (args content) writeBody(w io.Writer) error {
	for _, input := range args.inputs {
		err := writeBodyLineContent(w, input, args)
		if err != nil {
			return err
		}
	}
	return nil
}

func writeBodyLineContent(w io.Writer, input string, args content) error {
	reader, file, err := getReaderFile(input)
	if err != nil {
		return err
	}
	defer file.Close()
	err = contentRecords(input, reader, args, w)
	if err != nil {
		return err
	}
	return nil
}

func contentRecords(inputPath string, r *Reader, args content, w io.Writer) error {

	// initiate a count for the total length of the file, for each pattern (less the bases it excludes)
	l_totals := make([]int64, len(args.patterns))

	// initiate counts for each pattern
	n_totals := make([]int64, len(args.patterns))

	// iterate over every record in the fasta file
	for {
		record, err := r.ReadCalcBaseCounts()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		if args.writeFileNames && !args.perFile {
			_, err = w.Write([]byte(returnFileName(inputPath) + "\t"))
			if err != nil {
				return err
			}
		}
		if !args.perFile {
			_, err = w.Write([]byte(returnRecordName(record, args.writeDescriptions)))
			if err != nil {
				return err
			}
		}

		// iterate over all the patterns to be counted
		for i, p := range args.patterns {
			var n int64 = 0
			for _, b := range []byte(p.bases) {
				n += record.BaseCounts[b]
			}

			// this record's length for this pattern: less the bases it excludes from proportions
			l := record.Len
			for _, b := range []byte(p.exclude) {
				l -= record.BaseCounts[b]
			}
			l_totals[i] += l

			// the inverse: the bases that are not the given content, of all the record's bases for a count, or of
			// those that are not excluded for a proportion (so that it is a share of the same bases as its
			// denominator; a base both in the content and excluded is excluded)
			if p.inverse {
				if p.stat == "prop" {
					m := n
					for _, b := range []byte(p.bases) {
						if strings.IndexByte(p.exclude, b) >= 0 {
							m -= record.BaseCounts[b]
						}
					}
					n = l - m
				} else {
					n = record.Len - n
				}
			}

			// if the statistic is to be calculated per file, add this record's content count
			// and length to the total, else write this records statistic.
			if args.perFile {
				n_totals[i] += n
			} else {
				// print a count or a proportion
				switch p.stat {
				case "count":
					_, err = w.Write([]byte("\t" + strconv.FormatInt(n, 10)))
					if err != nil {
						return err
					}
				case "prop":
					proportion := float64(n) / float64(l)
					_, err = w.Write([]byte("\t" + strconv.FormatFloat(proportion, 'f', 6, 64)))
					if err != nil {
						return err
					}
				default:
					return errors.New("unknown content statistic")
				}
			}
		}
		if !args.perFile {
			_, err = w.Write([]byte("\n"))
			if err != nil {
				return err
			}
		}
	}

	if args.perFile {
		_, err := w.Write([]byte(returnFileName(inputPath)))
		if err != nil {
			return err
		}
		for i, p := range args.patterns {
			switch p.stat {
			case "count":
				_, err := w.Write([]byte("\t" + strconv.FormatInt(n_totals[i], 10)))
				if err != nil {
					return err
				}
			case "prop":
				proportion := float64(n_totals[i]) / float64(l_totals[i])
				_, err := w.Write([]byte("\t" + strconv.FormatFloat(proportion, 'f', 6, 64)))
				if err != nil {
					return err
				}
			default:
				return errors.New("unknown content statistic")
			}
		}
		_, err = w.Write([]byte("\n"))
		if err != nil {
			return err
		}
	}

	return nil
}
