package morphhb

import "github.com/mniak/biblia/tools/biblia/bible"

var FileNames = map[bible.BookCode]string{
	"GEN": "Gen.xml", "EXO": "Exod.xml", "LEV": "Lev.xml", "NUM": "Num.xml", "DEU": "Deut.xml",
	"JOS": "Josh.xml", "JDG": "Judg.xml", "RUT": "Ruth.xml", "1SA": "1Sam.xml", "2SA": "2Sam.xml",
	"1KI": "1Kgs.xml", "2KI": "2Kgs.xml", "1CH": "1Chr.xml", "2CH": "2Chr.xml", "EZR": "Ezra.xml",
	"NEH": "Neh.xml", "EST": "Esth.xml", "JOB": "Job.xml", "PSA": "Ps.xml", "PRO": "Prov.xml",
	"ECC": "Eccl.xml", "SNG": "Song.xml", "ISA": "Isa.xml", "JER": "Jer.xml", "LAM": "Lam.xml",
	"EZK": "Ezek.xml", "DAN": "Dan.xml", "HOS": "Hos.xml", "JOL": "Joel.xml", "AMO": "Amos.xml",
	"OBA": "Obad.xml", "JON": "Jonah.xml", "MIC": "Mic.xml", "NAM": "Nah.xml", "HAB": "Hab.xml",
	"ZEP": "Zeph.xml", "HAG": "Hag.xml", "ZEC": "Zech.xml", "MAL": "Mal.xml",
}
