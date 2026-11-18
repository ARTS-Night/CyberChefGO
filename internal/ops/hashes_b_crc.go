package ops

import (
	"context"
	"fmt"
	"io"
	"math"
	"math/big"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"
)

// hashesBCRCModel describes a CRC in the usual Rocksoft/Riverside notation.
// The numeric fields are kept as hex strings so widths above 64 bits work too.
type hashesBCRCModel struct {
	width                 uint
	poly, init, xorOut    string
	reflectIn, reflectOut bool
}

var hashesBCRCNames = []string{
	"Custom",
	"CRC-3/GSM",
	"CRC-3/ROHC",
	"CRC-4/G-704",
	"CRC-4/INTERLAKEN",
	"CRC-4/ITU",
	"CRC-5/EPC",
	"CRC-5/EPC-C1G2",
	"CRC-5/G-704",
	"CRC-5/ITU",
	"CRC-5/USB",
	"CRC-6/CDMA2000-A",
	"CRC-6/CDMA2000-B",
	"CRC-6/DARC",
	"CRC-6/G-704",
	"CRC-6/GSM",
	"CRC-6/ITU",
	"CRC-7/MMC",
	"CRC-7/ROHC",
	"CRC-7/UMTS",
	"CRC-8",
	"CRC-8/8H2F",
	"CRC-8/AES",
	"CRC-8/AUTOSAR",
	"CRC-8/BLUETOOTH",
	"CRC-8/CDMA2000",
	"CRC-8/DARC",
	"CRC-8/DVB-S2",
	"CRC-8/EBU",
	"CRC-8/GSM-A",
	"CRC-8/GSM-B",
	"CRC-8/HITAG",
	"CRC-8/I-432-1",
	"CRC-8/I-CODE",
	"CRC-8/ITU",
	"CRC-8/LTE",
	"CRC-8/MAXIM",
	"CRC-8/MAXIM-DOW",
	"CRC-8/MIFARE-MAD",
	"CRC-8/NRSC-5",
	"CRC-8/OPENSAFETY",
	"CRC-8/ROHC",
	"CRC-8/SAE-J1850",
	"CRC-8/SAE-J1850-ZERO",
	"CRC-8/SMBUS",
	"CRC-8/TECH-3250",
	"CRC-8/WCDMA",
	"CRC-10/ATM",
	"CRC-10/CDMA2000",
	"CRC-10/GSM",
	"CRC-10/I-610",
	"CRC-11/FLEXRAY",
	"CRC-11/UMTS",
	"CRC-12/3GPP",
	"CRC-12/CDMA2000",
	"CRC-12/DECT",
	"CRC-12/GSM",
	"CRC-12/UMTS",
	"CRC-13/BBC",
	"CRC-14/DARC",
	"CRC-14/GSM",
	"CRC-15/CAN",
	"CRC-15/MPT1327",
	"CRC-16",
	"CRC-16/A",
	"CRC-16/ACORN",
	"CRC-16/ARC",
	"CRC-16/AUG-CCITT",
	"CRC-16/AUTOSAR",
	"CRC-16/B",
	"CRC-16/BLUETOOTH",
	"CRC-16/BUYPASS",
	"CRC-16/CCITT",
	"CRC-16/CCITT-FALSE",
	"CRC-16/CCITT-TRUE",
	"CRC-16/CCITT-ZERO",
	"CRC-16/CDMA2000",
	"CRC-16/CMS",
	"CRC-16/DARC",
	"CRC-16/DDS-110",
	"CRC-16/DECT-R",
	"CRC-16/DECT-X",
	"CRC-16/DNP",
	"CRC-16/EN-13757",
	"CRC-16/EPC",
	"CRC-16/EPC-C1G2",
	"CRC-16/GENIBUS",
	"CRC-16/GSM",
	"CRC-16/I-CODE",
	"CRC-16/IBM",
	"CRC-16/IBM-3740",
	"CRC-16/IBM-SDLC",
	"CRC-16/IEC-61158-2",
	"CRC-16/ISO-HDLC",
	"CRC-16/ISO-IEC-14443-3-A",
	"CRC-16/ISO-IEC-14443-3-B",
	"CRC-16/KERMIT",
	"CRC-16/LHA",
	"CRC-16/LJ1200",
	"CRC-16/LTE",
	"CRC-16/M17",
	"CRC-16/MAXIM",
	"CRC-16/MAXIM-DOW",
	"CRC-16/MCRF4XX",
	"CRC-16/MODBUS",
	"CRC-16/NRSC-5",
	"CRC-16/OPENSAFETY-A",
	"CRC-16/OPENSAFETY-B",
	"CRC-16/PROFIBUS",
	"CRC-16/RIELLO",
	"CRC-16/SPI-FUJITSU",
	"CRC-16/T10-DIF",
	"CRC-16/TELEDISK",
	"CRC-16/TMS37157",
	"CRC-16/UMTS",
	"CRC-16/USB",
	"CRC-16/V-41-LSB",
	"CRC-16/V-41-MSB",
	"CRC-16/VERIFONE",
	"CRC-16/X-25",
	"CRC-16/XMODEM",
	"CRC-16/ZMODEM",
	"CRC-17/CAN-FD",
	"CRC-21/CAN-FD",
	"CRC-24/BLE",
	"CRC-24/FLEXRAY-A",
	"CRC-24/FLEXRAY-B",
	"CRC-24/INTERLAKEN",
	"CRC-24/LTE-A",
	"CRC-24/LTE-B",
	"CRC-24/OPENPGP",
	"CRC-24/OS-9",
	"CRC-30/CDMA",
	"CRC-31/PHILIPS",
	"CRC-32",
	"CRC-32/AAL5",
	"CRC-32/ADCCP",
	"CRC-32/AIXM",
	"CRC-32/AUTOSAR",
	"CRC-32/BASE91-C",
	"CRC-32/BASE91-D",
	"CRC-32/BZIP2",
	"CRC-32/C",
	"CRC-32/CASTAGNOLI",
	"CRC-32/CD-ROM-EDC",
	"CRC-32/CKSUM",
	"CRC-32/D",
	"CRC-32/DECT-B",
	"CRC-32/INTERLAKEN",
	"CRC-32/ISCSI",
	"CRC-32/ISO-HDLC",
	"CRC-32/JAMCRC",
	"CRC-32/MEF",
	"CRC-32/MPEG-2",
	"CRC-32/NVME",
	"CRC-32/PKZIP",
	"CRC-32/POSIX",
	"CRC-32/Q",
	"CRC-32/SATA",
	"CRC-32/V-42",
	"CRC-32/XFER",
	"CRC-32/XZ",
	"CRC-40/GSM",
	"CRC-64/ECMA-182",
	"CRC-64/GO-ECMA",
	"CRC-64/GO-ISO",
	"CRC-64/MS",
	"CRC-64/NVME",
	"CRC-64/REDIS",
	"CRC-64/WE",
	"CRC-64/XZ",
	"CRC-82/DARC",
}

var hashesBCRCModels = map[string]hashesBCRCModel{
	"CRC-3/GSM":                {width: 3, poly: "3", init: "0", xorOut: "7", reflectIn: false, reflectOut: false},
	"CRC-3/ROHC":               {width: 3, poly: "3", init: "7", xorOut: "0", reflectIn: true, reflectOut: true},
	"CRC-4/G-704":              {width: 4, poly: "3", init: "0", xorOut: "0", reflectIn: true, reflectOut: true},
	"CRC-4/INTERLAKEN":         {width: 4, poly: "3", init: "F", xorOut: "F", reflectIn: false, reflectOut: false},
	"CRC-4/ITU":                {width: 4, poly: "3", init: "0", xorOut: "0", reflectIn: true, reflectOut: true},
	"CRC-5/EPC":                {width: 5, poly: "09", init: "09", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-5/EPC-C1G2":           {width: 5, poly: "09", init: "09", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-5/G-704":              {width: 5, poly: "15", init: "00", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-5/ITU":                {width: 5, poly: "15", init: "00", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-5/USB":                {width: 5, poly: "05", init: "1F", xorOut: "1F", reflectIn: true, reflectOut: true},
	"CRC-6/CDMA2000-A":         {width: 6, poly: "27", init: "3F", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-6/CDMA2000-B":         {width: 6, poly: "07", init: "3F", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-6/DARC":               {width: 6, poly: "19", init: "00", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-6/G-704":              {width: 6, poly: "03", init: "00", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-6/GSM":                {width: 6, poly: "2F", init: "00", xorOut: "3F", reflectIn: false, reflectOut: false},
	"CRC-6/ITU":                {width: 6, poly: "03", init: "00", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-7/MMC":                {width: 7, poly: "09", init: "00", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-7/ROHC":               {width: 7, poly: "4F", init: "7F", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-7/UMTS":               {width: 7, poly: "45", init: "00", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8":                    {width: 8, poly: "07", init: "00", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/8H2F":               {width: 8, poly: "2F", init: "FF", xorOut: "FF", reflectIn: false, reflectOut: false},
	"CRC-8/AES":                {width: 8, poly: "1D", init: "FF", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-8/AUTOSAR":            {width: 8, poly: "2F", init: "FF", xorOut: "FF", reflectIn: false, reflectOut: false},
	"CRC-8/BLUETOOTH":          {width: 8, poly: "A7", init: "00", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-8/CDMA2000":           {width: 8, poly: "9B", init: "FF", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/DARC":               {width: 8, poly: "39", init: "00", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-8/DVB-S2":             {width: 8, poly: "D5", init: "00", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/EBU":                {width: 8, poly: "1D", init: "FF", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-8/GSM-A":              {width: 8, poly: "1D", init: "00", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/GSM-B":              {width: 8, poly: "49", init: "00", xorOut: "FF", reflectIn: false, reflectOut: false},
	"CRC-8/HITAG":              {width: 8, poly: "1D", init: "FF", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/I-432-1":            {width: 8, poly: "07", init: "00", xorOut: "55", reflectIn: false, reflectOut: false},
	"CRC-8/I-CODE":             {width: 8, poly: "1D", init: "FD", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/ITU":                {width: 8, poly: "07", init: "00", xorOut: "55", reflectIn: false, reflectOut: false},
	"CRC-8/LTE":                {width: 8, poly: "9B", init: "00", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/MAXIM":              {width: 8, poly: "31", init: "00", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-8/MAXIM-DOW":          {width: 8, poly: "31", init: "00", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-8/MIFARE-MAD":         {width: 8, poly: "1D", init: "C7", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/NRSC-5":             {width: 8, poly: "31", init: "FF", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/OPENSAFETY":         {width: 8, poly: "2F", init: "00", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/ROHC":               {width: 8, poly: "07", init: "FF", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-8/SAE-J1850":          {width: 8, poly: "1D", init: "FF", xorOut: "FF", reflectIn: false, reflectOut: false},
	"CRC-8/SAE-J1850-ZERO":     {width: 8, poly: "1D", init: "00", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/SMBUS":              {width: 8, poly: "07", init: "00", xorOut: "00", reflectIn: false, reflectOut: false},
	"CRC-8/TECH-3250":          {width: 8, poly: "1D", init: "FF", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-8/WCDMA":              {width: 8, poly: "9B", init: "00", xorOut: "00", reflectIn: true, reflectOut: true},
	"CRC-10/ATM":               {width: 10, poly: "233", init: "000", xorOut: "000", reflectIn: false, reflectOut: false},
	"CRC-10/CDMA2000":          {width: 10, poly: "3D9", init: "3FF", xorOut: "000", reflectIn: false, reflectOut: false},
	"CRC-10/GSM":               {width: 10, poly: "175", init: "000", xorOut: "3FF", reflectIn: false, reflectOut: false},
	"CRC-10/I-610":             {width: 10, poly: "233", init: "000", xorOut: "000", reflectIn: false, reflectOut: false},
	"CRC-11/FLEXRAY":           {width: 11, poly: "385", init: "01A", xorOut: "000", reflectIn: false, reflectOut: false},
	"CRC-11/UMTS":              {width: 11, poly: "307", init: "000", xorOut: "000", reflectIn: false, reflectOut: false},
	"CRC-12/3GPP":              {width: 12, poly: "80F", init: "000", xorOut: "000", reflectIn: false, reflectOut: true},
	"CRC-12/CDMA2000":          {width: 12, poly: "F13", init: "FFF", xorOut: "000", reflectIn: false, reflectOut: false},
	"CRC-12/DECT":              {width: 12, poly: "80F", init: "000", xorOut: "000", reflectIn: false, reflectOut: false},
	"CRC-12/GSM":               {width: 12, poly: "D31", init: "000", xorOut: "FFF", reflectIn: false, reflectOut: false},
	"CRC-12/UMTS":              {width: 12, poly: "80F", init: "000", xorOut: "000", reflectIn: false, reflectOut: true},
	"CRC-13/BBC":               {width: 13, poly: "1CF5", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-14/DARC":              {width: 14, poly: "0805", init: "0000", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-14/GSM":               {width: 14, poly: "202D", init: "0000", xorOut: "3FFF", reflectIn: false, reflectOut: false},
	"CRC-15/CAN":               {width: 15, poly: "4599", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-15/MPT1327":           {width: 15, poly: "6815", init: "0000", xorOut: "0001", reflectIn: false, reflectOut: false},
	"CRC-16":                   {width: 16, poly: "8005", init: "0000", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/A":                 {width: 16, poly: "1021", init: "C6C6", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/ACORN":             {width: 16, poly: "1021", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/ARC":               {width: 16, poly: "8005", init: "0000", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/AUG-CCITT":         {width: 16, poly: "1021", init: "1D0F", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/AUTOSAR":           {width: 16, poly: "1021", init: "FFFF", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/B":                 {width: 16, poly: "1021", init: "FFFF", xorOut: "FFFF", reflectIn: true, reflectOut: true},
	"CRC-16/BLUETOOTH":         {width: 16, poly: "1021", init: "0000", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/BUYPASS":           {width: 16, poly: "8005", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/CCITT":             {width: 16, poly: "1021", init: "0000", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/CCITT-FALSE":       {width: 16, poly: "1021", init: "FFFF", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/CCITT-TRUE":        {width: 16, poly: "1021", init: "0000", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/CCITT-ZERO":        {width: 16, poly: "1021", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/CDMA2000":          {width: 16, poly: "C867", init: "FFFF", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/CMS":               {width: 16, poly: "8005", init: "FFFF", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/DARC":              {width: 16, poly: "1021", init: "FFFF", xorOut: "FFFF", reflectIn: false, reflectOut: false},
	"CRC-16/DDS-110":           {width: 16, poly: "8005", init: "800D", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/DECT-R":            {width: 16, poly: "0589", init: "0000", xorOut: "0001", reflectIn: false, reflectOut: false},
	"CRC-16/DECT-X":            {width: 16, poly: "0589", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/DNP":               {width: 16, poly: "3D65", init: "0000", xorOut: "FFFF", reflectIn: true, reflectOut: true},
	"CRC-16/EN-13757":          {width: 16, poly: "3D65", init: "0000", xorOut: "FFFF", reflectIn: false, reflectOut: false},
	"CRC-16/EPC":               {width: 16, poly: "1021", init: "FFFF", xorOut: "FFFF", reflectIn: false, reflectOut: false},
	"CRC-16/EPC-C1G2":          {width: 16, poly: "1021", init: "FFFF", xorOut: "FFFF", reflectIn: false, reflectOut: false},
	"CRC-16/GENIBUS":           {width: 16, poly: "1021", init: "FFFF", xorOut: "FFFF", reflectIn: false, reflectOut: false},
	"CRC-16/GSM":               {width: 16, poly: "1021", init: "0000", xorOut: "FFFF", reflectIn: false, reflectOut: false},
	"CRC-16/I-CODE":            {width: 16, poly: "1021", init: "FFFF", xorOut: "FFFF", reflectIn: false, reflectOut: false},
	"CRC-16/IBM":               {width: 16, poly: "8005", init: "0000", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/IBM-3740":          {width: 16, poly: "1021", init: "FFFF", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/IBM-SDLC":          {width: 16, poly: "1021", init: "FFFF", xorOut: "FFFF", reflectIn: true, reflectOut: true},
	"CRC-16/IEC-61158-2":       {width: 16, poly: "1DCF", init: "FFFF", xorOut: "FFFF", reflectIn: false, reflectOut: false},
	"CRC-16/ISO-HDLC":          {width: 16, poly: "1021", init: "FFFF", xorOut: "FFFF", reflectIn: true, reflectOut: true},
	"CRC-16/ISO-IEC-14443-3-A": {width: 16, poly: "1021", init: "C6C6", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/ISO-IEC-14443-3-B": {width: 16, poly: "1021", init: "FFFF", xorOut: "FFFF", reflectIn: true, reflectOut: true},
	"CRC-16/KERMIT":            {width: 16, poly: "1021", init: "0000", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/LHA":               {width: 16, poly: "8005", init: "0000", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/LJ1200":            {width: 16, poly: "6F63", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/LTE":               {width: 16, poly: "1021", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/M17":               {width: 16, poly: "5935", init: "FFFF", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/MAXIM":             {width: 16, poly: "8005", init: "0000", xorOut: "FFFF", reflectIn: true, reflectOut: true},
	"CRC-16/MAXIM-DOW":         {width: 16, poly: "8005", init: "0000", xorOut: "FFFF", reflectIn: true, reflectOut: true},
	"CRC-16/MCRF4XX":           {width: 16, poly: "1021", init: "FFFF", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/MODBUS":            {width: 16, poly: "8005", init: "FFFF", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/NRSC-5":            {width: 16, poly: "080B", init: "FFFF", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/OPENSAFETY-A":      {width: 16, poly: "5935", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/OPENSAFETY-B":      {width: 16, poly: "755B", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/PROFIBUS":          {width: 16, poly: "1DCF", init: "FFFF", xorOut: "FFFF", reflectIn: false, reflectOut: false},
	"CRC-16/RIELLO":            {width: 16, poly: "1021", init: "B2AA", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/SPI-FUJITSU":       {width: 16, poly: "1021", init: "1D0F", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/T10-DIF":           {width: 16, poly: "8BB7", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/TELEDISK":          {width: 16, poly: "A097", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/TMS37157":          {width: 16, poly: "1021", init: "89EC", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/UMTS":              {width: 16, poly: "8005", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/USB":               {width: 16, poly: "8005", init: "FFFF", xorOut: "FFFF", reflectIn: true, reflectOut: true},
	"CRC-16/V-41-LSB":          {width: 16, poly: "1021", init: "0000", xorOut: "0000", reflectIn: true, reflectOut: true},
	"CRC-16/V-41-MSB":          {width: 16, poly: "1021", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/VERIFONE":          {width: 16, poly: "8005", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/X-25":              {width: 16, poly: "1021", init: "FFFF", xorOut: "FFFF", reflectIn: true, reflectOut: true},
	"CRC-16/XMODEM":            {width: 16, poly: "1021", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-16/ZMODEM":            {width: 16, poly: "1021", init: "0000", xorOut: "0000", reflectIn: false, reflectOut: false},
	"CRC-17/CAN-FD":            {width: 17, poly: "1685B", init: "00000", xorOut: "00000", reflectIn: false, reflectOut: false},
	"CRC-21/CAN-FD":            {width: 21, poly: "102899", init: "000000", xorOut: "000000", reflectIn: false, reflectOut: false},
	"CRC-24/BLE":               {width: 24, poly: "00065B", init: "555555", xorOut: "000000", reflectIn: true, reflectOut: true},
	"CRC-24/FLEXRAY-A":         {width: 24, poly: "5D6DCB", init: "FEDCBA", xorOut: "000000", reflectIn: false, reflectOut: false},
	"CRC-24/FLEXRAY-B":         {width: 24, poly: "5D6DCB", init: "ABCDEF", xorOut: "000000", reflectIn: false, reflectOut: false},
	"CRC-24/INTERLAKEN":        {width: 24, poly: "328B63", init: "FFFFFF", xorOut: "FFFFFF", reflectIn: false, reflectOut: false},
	"CRC-24/LTE-A":             {width: 24, poly: "864CFB", init: "000000", xorOut: "000000", reflectIn: false, reflectOut: false},
	"CRC-24/LTE-B":             {width: 24, poly: "800063", init: "000000", xorOut: "000000", reflectIn: false, reflectOut: false},
	"CRC-24/OPENPGP":           {width: 24, poly: "864CFB", init: "B704CE", xorOut: "000000", reflectIn: false, reflectOut: false},
	"CRC-24/OS-9":              {width: 24, poly: "800063", init: "FFFFFF", xorOut: "FFFFFF", reflectIn: false, reflectOut: false},
	"CRC-30/CDMA":              {width: 30, poly: "2030B9C7", init: "3FFFFFFF", xorOut: "3FFFFFFF", reflectIn: false, reflectOut: false},
	"CRC-31/PHILIPS":           {width: 31, poly: "04C11DB7", init: "7FFFFFFF", xorOut: "7FFFFFFF", reflectIn: false, reflectOut: false},
	"CRC-32":                   {width: 32, poly: "04C11DB7", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/AAL5":              {width: 32, poly: "04C11DB7", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: false, reflectOut: false},
	"CRC-32/ADCCP":             {width: 32, poly: "04C11DB7", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/AIXM":              {width: 32, poly: "814141AB", init: "00000000", xorOut: "00000000", reflectIn: false, reflectOut: false},
	"CRC-32/AUTOSAR":           {width: 32, poly: "F4ACFB13", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/BASE91-C":          {width: 32, poly: "1EDC6F41", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/BASE91-D":          {width: 32, poly: "A833982B", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/BZIP2":             {width: 32, poly: "04C11DB7", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: false, reflectOut: false},
	"CRC-32/C":                 {width: 32, poly: "1EDC6F41", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/CASTAGNOLI":        {width: 32, poly: "1EDC6F41", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/CD-ROM-EDC":        {width: 32, poly: "8001801B", init: "00000000", xorOut: "00000000", reflectIn: true, reflectOut: true},
	"CRC-32/CKSUM":             {width: 32, poly: "04C11DB7", init: "00000000", xorOut: "FFFFFFFF", reflectIn: false, reflectOut: false},
	"CRC-32/D":                 {width: 32, poly: "A833982B", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/DECT-B":            {width: 32, poly: "04C11DB7", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: false, reflectOut: false},
	"CRC-32/INTERLAKEN":        {width: 32, poly: "1EDC6F41", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/ISCSI":             {width: 32, poly: "1EDC6F41", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/ISO-HDLC":          {width: 32, poly: "04C11DB7", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/JAMCRC":            {width: 32, poly: "04C11DB7", init: "FFFFFFFF", xorOut: "00000000", reflectIn: true, reflectOut: true},
	"CRC-32/MEF":               {width: 32, poly: "741B8CD7", init: "FFFFFFFF", xorOut: "00000000", reflectIn: true, reflectOut: true},
	"CRC-32/MPEG-2":            {width: 32, poly: "04C11DB7", init: "FFFFFFFF", xorOut: "00000000", reflectIn: false, reflectOut: false},
	"CRC-32/NVME":              {width: 32, poly: "1EDC6F41", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/PKZIP":             {width: 32, poly: "04C11DB7", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/POSIX":             {width: 32, poly: "04C11DB7", init: "00000000", xorOut: "FFFFFFFF", reflectIn: false, reflectOut: false},
	"CRC-32/Q":                 {width: 32, poly: "814141AB", init: "00000000", xorOut: "00000000", reflectIn: false, reflectOut: false},
	"CRC-32/SATA":              {width: 32, poly: "04C11DB7", init: "52325032", xorOut: "00000000", reflectIn: false, reflectOut: false},
	"CRC-32/V-42":              {width: 32, poly: "04C11DB7", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-32/XFER":              {width: 32, poly: "000000AF", init: "00000000", xorOut: "00000000", reflectIn: false, reflectOut: false},
	"CRC-32/XZ":                {width: 32, poly: "04C11DB7", init: "FFFFFFFF", xorOut: "FFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-40/GSM":               {width: 40, poly: "0004820009", init: "0000000000", xorOut: "FFFFFFFFFF", reflectIn: false, reflectOut: false},
	"CRC-64/ECMA-182":          {width: 64, poly: "42F0E1EBA9EA3693", init: "0000000000000000", xorOut: "0000000000000000", reflectIn: false, reflectOut: false},
	"CRC-64/GO-ECMA":           {width: 64, poly: "42F0E1EBA9EA3693", init: "FFFFFFFFFFFFFFFF", xorOut: "FFFFFFFFFFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-64/GO-ISO":            {width: 64, poly: "000000000000001B", init: "FFFFFFFFFFFFFFFF", xorOut: "FFFFFFFFFFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-64/MS":                {width: 64, poly: "259C84CBA6426349", init: "FFFFFFFFFFFFFFFF", xorOut: "0000000000000000", reflectIn: true, reflectOut: true},
	"CRC-64/NVME":              {width: 64, poly: "AD93D23594C93659", init: "FFFFFFFFFFFFFFFF", xorOut: "FFFFFFFFFFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-64/REDIS":             {width: 64, poly: "AD93D23594C935A9", init: "0000000000000000", xorOut: "0000000000000000", reflectIn: true, reflectOut: true},
	"CRC-64/WE":                {width: 64, poly: "42F0E1EBA9EA3693", init: "FFFFFFFFFFFFFFFF", xorOut: "FFFFFFFFFFFFFFFF", reflectIn: false, reflectOut: false},
	"CRC-64/XZ":                {width: 64, poly: "42F0E1EBA9EA3693", init: "FFFFFFFFFFFFFFFF", xorOut: "FFFFFFFFFFFFFFFF", reflectIn: true, reflectOut: true},
	"CRC-82/DARC":              {width: 82, poly: "0308C0111011401440411", init: "000000000000000000000", xorOut: "000000000000000000000", reflectIn: true, reflectOut: true},
}

func hashesBParseHex(s string) (*big.Int, error) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(s), "0x"), "0X"))
	s = strings.NewReplacer(" ", "", "_", "").Replace(s)
	v, ok := new(big.Int).SetString(s, 16)
	if !ok {
		return nil, fmt.Errorf("invalid hex number %q", s)
	}
	return v, nil
}

// hashesBCRC64 computes CRCs up to 64 bits with plain integer arithmetic.
func hashesBCRC64(model hashesBCRCModel, data []byte) (uint64, error) {
	parse := func(s string) (uint64, error) {
		v, err := hashesBParseHex(s)
		if err != nil {
			return 0, err
		}
		if v.BitLen() > 64 {
			return 0, fmt.Errorf("value does not fit in 64 bits")
		}
		return v.Uint64(), nil
	}
	poly, err := parse(model.poly)
	if err != nil {
		return 0, err
	}
	init, err := parse(model.init)
	if err != nil {
		return 0, err
	}
	xorOut, err := parse(model.xorOut)
	if err != nil {
		return 0, err
	}
	if model.width == 0 || model.width > 64 {
		return 0, fmt.Errorf("unsupported CRC width %d", model.width)
	}
	mask := uint64(math.MaxUint64)
	if model.width < 64 {
		mask = (uint64(1) << model.width) - 1
	}
	top := uint64(1) << (model.width - 1)
	rem := init & mask
	for _, c := range data {
		v := uint64(c)
		if model.reflectIn {
			v = uint64(hashesBReverse8(byte(c)))
		}
		for bit := uint32(0x80); bit != 0; bit >>= 1 {
			high := rem & top
			rem = (rem << 1) & mask
			if v&uint64(bit) != 0 {
				high ^= top
			}
			if high != 0 {
				rem ^= poly
			}
		}
	}
	if model.reflectOut {
		rem = bitsReverse64(rem) >> (64 - model.width)
	}
	return rem ^ xorOut, nil
}

func hashesBReverse8(b byte) byte {
	var out byte
	for i := 0; i < 8; i++ {
		out = (out << 1) | (b & 1)
		b >>= 1
	}
	return out
}

func bitsReverse64(v uint64) uint64 {
	v = ((v >> 1) & 0x5555555555555555) | ((v & 0x5555555555555555) << 1)
	v = ((v >> 2) & 0x3333333333333333) | ((v & 0x3333333333333333) << 2)
	v = ((v >> 4) & 0x0F0F0F0F0F0F0F0F) | ((v & 0x0F0F0F0F0F0F0F0F) << 4)
	return bitsReorderBytes(v)
}

func bitsReorderBytes(v uint64) uint64 {
	return ((v & 0xff00000000000000) >> 56) |
		((v & 0x00ff000000000000) >> 40) |
		((v & 0x0000ff0000000000) >> 24) |
		((v & 0x000000ff00000000) >> 8) |
		((v & 0x00000000ff000000) << 8) |
		((v & 0x0000000000ff0000) << 24) |
		((v & 0x000000000000ff00) << 40) |
		((v & 0x00000000000000ff) << 56)
}

// hashesBCRCBignum handles widths above 64 bits (CRC-82/DARC and custom ones).
func hashesBCRCBignum(model hashesBCRCModel, data []byte) (*big.Int, error) {
	poly, err := hashesBParseHex(model.poly)
	if err != nil {
		return nil, err
	}
	init, err := hashesBParseHex(model.init)
	if err != nil {
		return nil, err
	}
	xorOut, err := hashesBParseHex(model.xorOut)
	if err != nil {
		return nil, err
	}
	w := model.width
	if w == 0 || w > 512 {
		return nil, fmt.Errorf("unsupported CRC width %d", w)
	}
	mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), w), big.NewInt(1))
	top := new(big.Int).Lsh(big.NewInt(1), w-1)
	rem := new(big.Int).And(init, mask)
	high := new(big.Int)
	tmp := new(big.Int)
	cur := new(big.Int)
	for _, c := range data {
		v := uint64(c)
		if model.reflectIn {
			v = uint64(hashesBReverse8(byte(c)))
		}
		for bit := uint32(0x80); bit != 0; bit >>= 1 {
			high.And(rem, top)
			rem.Lsh(rem, 1).And(rem, mask)
			if v&uint64(bit) != 0 {
				high.Xor(high, top)
			}
			if high.Sign() != 0 {
				rem.Xor(rem, poly)
			}
		}
	}
	if model.reflectOut {
		tmp.SetInt64(0)
		cur.Set(rem)
		for i := uint(0); i < w; i++ {
			tmp.Lsh(tmp, 1)
			tmp.Or(tmp, new(big.Int).And(cur, big.NewInt(1)))
			cur.Rsh(cur, 1)
		}
		rem.Set(tmp)
	}
	return rem.Xor(rem, xorOut), nil
}

// hashesBCRC computes a CRC and formats it like CyberChef: lowercase hex,
// zero padded to the width in nibbles.
func hashesBCRC(model hashesBCRCModel, data []byte) (string, error) {
	if model.width == 0 || model.width > 512 {
		return "", fmt.Errorf("unsupported CRC width %d", model.width)
	}
	if model.width <= 64 {
		v, err := hashesBCRC64(model, data)
		if err != nil {
			return "", err
		}
		width := int((model.width + 3) / 4)
		return fmt.Sprintf("%0*x", width, v), nil
	}
	v, err := hashesBCRCBignum(model, data)
	if err != nil {
		return "", err
	}
	width := int((model.width + 3) / 4)
	return fmt.Sprintf("%0*s", width, v.Text(16)), nil
}

func hashesBParseCustomCRC(args []any) (hashesBCRCModel, error) {
	widthToggle := engine.ArgToggle(args, 1, "Decimal", "0")
	w, err := strconv.ParseUint(strings.TrimSpace(widthToggle.String), 10, 16)
	if err != nil || w == 0 || w > 512 {
		return hashesBCRCModel{}, fmt.Errorf("invalid CRC width")
	}
	parseHexArg := func(i int) (string, error) {
		t := engine.ArgToggle(args, i, "Hex", "0")
		v, err := hashesBParseHex(t.String)
		if err != nil {
			return "", err
		}
		if v.BitLen() > int(w) {
			return "", fmt.Errorf("custom CRC value wider than the chosen width")
		}
		return v.Text(16), nil
	}
	poly, err := parseHexArg(2)
	if err != nil {
		return hashesBCRCModel{}, err
	}
	init, err := parseHexArg(3)
	if err != nil {
		return hashesBCRCModel{}, err
	}
	xorOut, err := parseHexArg(6)
	if err != nil {
		return hashesBCRCModel{}, err
	}
	return hashesBCRCModel{
		width:      uint(w),
		poly:       poly,
		init:       init,
		xorOut:     xorOut,
		reflectIn:  engine.ArgString(args, 4, "False") == "True",
		reflectOut: engine.ArgString(args, 5, "False") == "True",
	}, nil
}

func registerHashesBCRC(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "CRC_Checksum", Name: "CRC Checksum", Category: "Hashing",
		Description: "Cyclic Redundancy Check with all common presets or a custom polynomial.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Algorithm", Type: "option", Value: "Custom", Options: hashesBCRCNames},
			{Name: "Width (bits)", Type: "toggleString", Value: map[string]any{"option": "Decimal", "string": "0"}, Hint: "Custom only"},
			{Name: "Polynomial", Type: "toggleString", Value: map[string]any{"option": "Hex", "string": "0"}, Hint: "Custom only"},
			{Name: "Initialization", Type: "toggleString", Value: map[string]any{"option": "Hex", "string": "0"}, Hint: "Custom only"},
			{Name: "Reflect input", Type: "option", Value: "True", Options: []string{"True", "False"}},
			{Name: "Reflect output", Type: "option", Value: "True", Options: []string{"True", "False"}},
			{Name: "Xor Output", Type: "toggleString", Value: map[string]any{"option": "Hex", "string": "0"}, Hint: "Custom only"},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			algo := engine.ArgString(args, 0, "Custom")
			var model hashesBCRCModel
			if algo == "Custom" {
				var err error
				model, err = hashesBParseCustomCRC(args)
				if err != nil {
					return nil, err
				}
			} else {
				var ok bool
				model, ok = hashesBCRCModels[algo]
				if !ok {
					return nil, fmt.Errorf("unknown CRC algorithm %q", algo)
				}
			}
			state, err := newHashesBCRCState(model)
			if err != nil {
				return nil, err
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				if _, err := io.CopyBuffer(state, engine.CtxReader{Ctx: ctx, R: r}, make([]byte, engine.BufSize)); err != nil {
					return err
				}
				_, err := io.WriteString(w, state.String())
				return err
			}), nil
		},
	})

	type checksumEntry struct {
		name    string
		crc     string
		special string
	}
	var checksums = []checksumEntry{
		{name: "CRC-3/GSM", crc: "CRC-3/GSM"},
		{name: "CRC-3/ROHC", crc: "CRC-3/ROHC"},
		{name: "CRC-4/G-704", crc: "CRC-4/G-704"},
		{name: "CRC-4/INTERLAKEN", crc: "CRC-4/INTERLAKEN"},
		{name: "CRC-4/ITU", crc: "CRC-4/ITU"},
		{name: "CRC-5/EPC", crc: "CRC-5/EPC"},
		{name: "CRC-5/EPC-C1G2", crc: "CRC-5/EPC-C1G2"},
		{name: "CRC-5/G-704", crc: "CRC-5/G-704"},
		{name: "CRC-5/ITU", crc: "CRC-5/ITU"},
		{name: "CRC-5/USB", crc: "CRC-5/USB"},
		{name: "CRC-6/CDMA2000-A", crc: "CRC-6/CDMA2000-A"},
		{name: "CRC-6/CDMA2000-B", crc: "CRC-6/CDMA2000-B"},
		{name: "CRC-6/DARC", crc: "CRC-6/DARC"},
		{name: "CRC-6/G-704", crc: "CRC-6/G-704"},
		{name: "CRC-6/GSM", crc: "CRC-6/GSM"},
		{name: "CRC-6/ITU", crc: "CRC-6/ITU"},
		{name: "CRC-7/MMC", crc: "CRC-7/MMC"},
		{name: "CRC-7/ROHC", crc: "CRC-7/ROHC"},
		{name: "CRC-7/UMTS", crc: "CRC-7/UMTS"},
		{name: "CRC-8", crc: "CRC-8"},
		{name: "CRC-8/8H2F", crc: "CRC-8/8H2F"},
		{name: "CRC-8/AES", crc: "CRC-8/AES"},
		{name: "CRC-8/AUTOSAR", crc: "CRC-8/AUTOSAR"},
		{name: "CRC-8/BLUETOOTH", crc: "CRC-8/BLUETOOTH"},
		{name: "CRC-8/CDMA2000", crc: "CRC-8/CDMA2000"},
		{name: "CRC-8/DARC", crc: "CRC-8/DARC"},
		{name: "CRC-8/DVB-S2", crc: "CRC-8/DVB-S2"},
		{name: "CRC-8/EBU", crc: "CRC-8/EBU"},
		{name: "CRC-8/GSM-A", crc: "CRC-8/GSM-A"},
		{name: "CRC-8/GSM-B", crc: "CRC-8/GSM-B"},
		{name: "CRC-8/HITAG", crc: "CRC-8/HITAG"},
		{name: "CRC-8/I-432-1", crc: "CRC-8/I-432-1"},
		{name: "CRC-8/I-CODE", crc: "CRC-8/I-CODE"},
		{name: "CRC-8/ITU", crc: "CRC-8/ITU"},
		{name: "CRC-8/LTE", crc: "CRC-8/LTE"},
		{name: "CRC-8/MAXIM", crc: "CRC-8/MAXIM"},
		{name: "CRC-8/MAXIM-DOW", crc: "CRC-8/MAXIM-DOW"},
		{name: "CRC-8/MIFARE-MAD", crc: "CRC-8/MIFARE-MAD"},
		{name: "CRC-8/NRSC-5", crc: "CRC-8/NRSC-5"},
		{name: "CRC-8/OPENSAFETY", crc: "CRC-8/OPENSAFETY"},
		{name: "CRC-8/ROHC", crc: "CRC-8/ROHC"},
		{name: "CRC-8/SAE-J1850", crc: "CRC-8/SAE-J1850"},
		{name: "CRC-8/SAE-J1850-ZERO", crc: "CRC-8/SAE-J1850-ZERO"},
		{name: "CRC-8/SMBUS", crc: "CRC-8/SMBUS"},
		{name: "CRC-8/TECH-3250", crc: "CRC-8/TECH-3250"},
		{name: "CRC-8/WCDMA", crc: "CRC-8/WCDMA"},
		{name: "Fletcher-8", special: "fletcher8"},
		{name: "CRC-10/ATM", crc: "CRC-10/ATM"},
		{name: "CRC-10/CDMA2000", crc: "CRC-10/CDMA2000"},
		{name: "CRC-10/GSM", crc: "CRC-10/GSM"},
		{name: "CRC-10/I-610", crc: "CRC-10/I-610"},
		{name: "CRC-11/FLEXRAY", crc: "CRC-11/FLEXRAY"},
		{name: "CRC-11/UMTS", crc: "CRC-11/UMTS"},
		{name: "CRC-12/3GPP", crc: "CRC-12/3GPP"},
		{name: "CRC-12/CDMA2000", crc: "CRC-12/CDMA2000"},
		{name: "CRC-12/DECT", crc: "CRC-12/DECT"},
		{name: "CRC-12/GSM", crc: "CRC-12/GSM"},
		{name: "CRC-12/UMTS", crc: "CRC-12/UMTS"},
		{name: "CRC-13/BBC", crc: "CRC-13/BBC"},
		{name: "CRC-14/DARC", crc: "CRC-14/DARC"},
		{name: "CRC-14/GSM", crc: "CRC-14/GSM"},
		{name: "CRC-15/CAN", crc: "CRC-15/CAN"},
		{name: "CRC-15/MPT1327", crc: "CRC-15/MPT1327"},
		{name: "CRC-16", crc: "CRC-16"},
		{name: "CRC-16/A", crc: "CRC-16/A"},
		{name: "CRC-16/ACORN", crc: "CRC-16/ACORN"},
		{name: "CRC-16/ARC", crc: "CRC-16/ARC"},
		{name: "CRC-16/AUG-CCITT", crc: "CRC-16/AUG-CCITT"},
		{name: "CRC-16/AUTOSAR", crc: "CRC-16/AUTOSAR"},
		{name: "CRC-16/B", crc: "CRC-16/B"},
		{name: "CRC-16/BLUETOOTH", crc: "CRC-16/BLUETOOTH"},
		{name: "CRC-16/BUYPASS", crc: "CRC-16/BUYPASS"},
		{name: "CRC-16/CCITT", crc: "CRC-16/CCITT"},
		{name: "CRC-16/CCITT-FALSE", crc: "CRC-16/CCITT-FALSE"},
		{name: "CRC-16/CCITT-TRUE", crc: "CRC-16/CCITT-TRUE"},
		{name: "CRC-16/CCITT-ZERO", crc: "CRC-16/CCITT-ZERO"},
		{name: "CRC-16/CDMA2000", crc: "CRC-16/CDMA2000"},
		{name: "CRC-16/CMS", crc: "CRC-16/CMS"},
		{name: "CRC-16/DARC", crc: "CRC-16/DARC"},
		{name: "CRC-16/DDS-110", crc: "CRC-16/DDS-110"},
		{name: "CRC-16/DECT-R", crc: "CRC-16/DECT-R"},
		{name: "CRC-16/DECT-X", crc: "CRC-16/DECT-X"},
		{name: "CRC-16/DNP", crc: "CRC-16/DNP"},
		{name: "CRC-16/EN-13757", crc: "CRC-16/EN-13757"},
		{name: "CRC-16/EPC", crc: "CRC-16/EPC"},
		{name: "CRC-16/EPC-C1G2", crc: "CRC-16/EPC-C1G2"},
		{name: "CRC-16/GENIBUS", crc: "CRC-16/GENIBUS"},
		{name: "CRC-16/GSM", crc: "CRC-16/GSM"},
		{name: "CRC-16/I-CODE", crc: "CRC-16/I-CODE"},
		{name: "CRC-16/IBM", crc: "CRC-16/IBM"},
		{name: "CRC-16/IBM-3740", crc: "CRC-16/IBM-3740"},
		{name: "CRC-16/IBM-SDLC", crc: "CRC-16/IBM-SDLC"},
		{name: "CRC-16/IEC-61158-2", crc: "CRC-16/IEC-61158-2"},
		{name: "CRC-16/ISO-HDLC", crc: "CRC-16/ISO-HDLC"},
		{name: "CRC-16/ISO-IEC-14443-3-A", crc: "CRC-16/ISO-IEC-14443-3-A"},
		{name: "CRC-16/ISO-IEC-14443-3-B", crc: "CRC-16/ISO-IEC-14443-3-B"},
		{name: "CRC-16/KERMIT", crc: "CRC-16/KERMIT"},
		{name: "CRC-16/LHA", crc: "CRC-16/LHA"},
		{name: "CRC-16/LJ1200", crc: "CRC-16/LJ1200"},
		{name: "CRC-16/LTE", crc: "CRC-16/LTE"},
		{name: "CRC-16/M17", crc: "CRC-16/M17"},
		{name: "CRC-16/MAXIM", crc: "CRC-16/MAXIM"},
		{name: "CRC-16/MAXIM-DOW", crc: "CRC-16/MAXIM-DOW"},
		{name: "CRC-16/MCRF4XX", crc: "CRC-16/MCRF4XX"},
		{name: "CRC-16/MODBUS", crc: "CRC-16/MODBUS"},
		{name: "CRC-16/NRSC-5", crc: "CRC-16/NRSC-5"},
		{name: "CRC-16/OPENSAFETY-A", crc: "CRC-16/OPENSAFETY-A"},
		{name: "CRC-16/OPENSAFETY-B", crc: "CRC-16/OPENSAFETY-B"},
		{name: "CRC-16/PROFIBUS", crc: "CRC-16/PROFIBUS"},
		{name: "CRC-16/RIELLO", crc: "CRC-16/RIELLO"},
		{name: "CRC-16/SPI-FUJITSU", crc: "CRC-16/SPI-FUJITSU"},
		{name: "CRC-16/T10-DIF", crc: "CRC-16/T10-DIF"},
		{name: "CRC-16/TELEDISK", crc: "CRC-16/TELEDISK"},
		{name: "CRC-16/TMS37157", crc: "CRC-16/TMS37157"},
		{name: "CRC-16/UMTS", crc: "CRC-16/UMTS"},
		{name: "CRC-16/USB", crc: "CRC-16/USB"},
		{name: "CRC-16/V-41-LSB", crc: "CRC-16/V-41-LSB"},
		{name: "CRC-16/V-41-MSB", crc: "CRC-16/V-41-MSB"},
		{name: "CRC-16/VERIFONE", crc: "CRC-16/VERIFONE"},
		{name: "CRC-16/X-25", crc: "CRC-16/X-25"},
		{name: "CRC-16/XMODEM", crc: "CRC-16/XMODEM"},
		{name: "CRC-16/ZMODEM", crc: "CRC-16/ZMODEM"},
		{name: "Fletcher-16", special: "fletcher16"},
		{name: "CRC-17/CAN-FD", crc: "CRC-17/CAN-FD"},
		{name: "CRC-21/CAN-FD", crc: "CRC-21/CAN-FD"},
		{name: "CRC-24/BLE", crc: "CRC-24/BLE"},
		{name: "CRC-24/FLEXRAY-A", crc: "CRC-24/FLEXRAY-A"},
		{name: "CRC-24/FLEXRAY-B", crc: "CRC-24/FLEXRAY-B"},
		{name: "CRC-24/INTERLAKEN", crc: "CRC-24/INTERLAKEN"},
		{name: "CRC-24/LTE-A", crc: "CRC-24/LTE-A"},
		{name: "CRC-24/LTE-B", crc: "CRC-24/LTE-B"},
		{name: "CRC-24/OPENPGP", crc: "CRC-24/OPENPGP"},
		{name: "CRC-24/OS-9", crc: "CRC-24/OS-9"},
		{name: "CRC-30/CDMA", crc: "CRC-30/CDMA"},
		{name: "CRC-31/PHILIPS", crc: "CRC-31/PHILIPS"},
		{name: "Adler-32", special: "adler32"},
		{name: "CRC-32", crc: "CRC-32"},
		{name: "CRC-32/AAL5", crc: "CRC-32/AAL5"},
		{name: "CRC-32/ADCCP", crc: "CRC-32/ADCCP"},
		{name: "CRC-32/AIXM", crc: "CRC-32/AIXM"},
		{name: "CRC-32/AUTOSAR", crc: "CRC-32/AUTOSAR"},
		{name: "CRC-32/BASE91-C", crc: "CRC-32/BASE91-C"},
		{name: "CRC-32/BASE91-D", crc: "CRC-32/BASE91-D"},
		{name: "CRC-32/BZIP2", crc: "CRC-32/BZIP2"},
		{name: "CRC-32/C", crc: "CRC-32/C"},
		{name: "CRC-32/CASTAGNOLI", crc: "CRC-32/CASTAGNOLI"},
		{name: "CRC-32/CD-ROM-EDC", crc: "CRC-32/CD-ROM-EDC"},
		{name: "CRC-32/CKSUM", crc: "CRC-32/CKSUM"},
		{name: "CRC-32/D", crc: "CRC-32/D"},
		{name: "CRC-32/DECT-B", crc: "CRC-32/DECT-B"},
		{name: "CRC-32/INTERLAKEN", crc: "CRC-32/INTERLAKEN"},
		{name: "CRC-32/ISCSI", crc: "CRC-32/ISCSI"},
		{name: "CRC-32/ISO-HDLC", crc: "CRC-32/ISO-HDLC"},
		{name: "CRC-32/JAMCRC", crc: "CRC-32/JAMCRC"},
		{name: "CRC-32/MEF", crc: "CRC-32/MEF"},
		{name: "CRC-32/MPEG-2", crc: "CRC-32/MPEG-2"},
		{name: "CRC-32/NVME", crc: "CRC-32/NVME"},
		{name: "CRC-32/PKZIP", crc: "CRC-32/PKZIP"},
		{name: "CRC-32/POSIX", crc: "CRC-32/POSIX"},
		{name: "CRC-32/Q", crc: "CRC-32/Q"},
		{name: "CRC-32/SATA", crc: "CRC-32/SATA"},
		{name: "CRC-32/V-42", crc: "CRC-32/V-42"},
		{name: "CRC-32/XFER", crc: "CRC-32/XFER"},
		{name: "CRC-32/XZ", crc: "CRC-32/XZ"},
		{name: "Fletcher-32", special: "fletcher32"},
		{name: "CRC-40/GSM", crc: "CRC-40/GSM"},
		{name: "CRC-64/ECMA-182", crc: "CRC-64/ECMA-182"},
		{name: "CRC-64/GO-ECMA", crc: "CRC-64/GO-ECMA"},
		{name: "CRC-64/GO-ISO", crc: "CRC-64/GO-ISO"},
		{name: "CRC-64/MS", crc: "CRC-64/MS"},
		{name: "CRC-64/NVME", crc: "CRC-64/NVME"},
		{name: "CRC-64/REDIS", crc: "CRC-64/REDIS"},
		{name: "CRC-64/WE", crc: "CRC-64/WE"},
		{name: "CRC-64/XZ", crc: "CRC-64/XZ"},
		{name: "Fletcher-64", special: "fletcher64"},
		{name: "CRC-82/DARC", crc: "CRC-82/DARC"},
	}

	register(reg, engine.Operation{
		ID: "Generate_all_checksums", Name: "Generate all checksums", Category: "Hashing",
		Description: "Generate every available checksum (CRC, Fletcher and Adler) for the input.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Length (bits)", Type: "option", Value: "All", Options: []string{"All", "3", "4", "5", "6", "7", "8", "10", "11", "12", "13", "14", "15", "16", "17", "21", "24", "30", "31", "32", "40", "64", "82"}},
			{Name: "Include names", Type: "boolean", Value: true},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			length := engine.ArgString(args, 0, "All")
			includeNames := engine.ArgBool(args, 1, true)
			type accumulator interface {
				io.Writer
				String() string
			}
			type selectedChecksum struct {
				name  string
				state accumulator
			}
			var selected []selectedChecksum
			for _, entry := range checksums {
				if length != "All" && length != hashesBChecksumBits(entry.name) {
					continue
				}
				var state accumulator
				var err error
				if entry.crc != "" {
					state, err = newHashesBCRCState(hashesBCRCModels[entry.crc])
				} else {
					state, err = newHashesBSpecialState(entry.special)
				}
				if err != nil {
					return nil, err
				}
				selected = append(selected, selectedChecksum{entry.name, state})
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					if n > 0 {
						for _, entry := range selected {
							if _, e := entry.state.Write(buf[:n]); e != nil {
								return e
							}
						}
					}
					if err == io.EOF {
						break
					}
					if err != nil {
						return err
					}
				}
				for _, entry := range selected {
					var err error
					if includeNames {
						if len(entry.name) < 25 {
							_, err = fmt.Fprintf(w, "%s:%s%s\n", entry.name, strings.Repeat(" ", 25-len(entry.name)), entry.state.String())
						} else {
							_, err = fmt.Fprintf(w, "%s:%s\n", entry.name, entry.state.String())
						}
					} else {
						_, err = fmt.Fprintln(w, entry.state.String())
					}
					if err != nil {
						return err
					}
				}
				return nil
			}), nil
		},
	})
}

func hashesBChecksumBits(name string) string {
	start := strings.Index(name, "-")
	if start < 0 {
		return ""
	}
	rest := name[start+1:]
	end := strings.IndexAny(rest, "/ ")
	if end < 0 {
		end = len(rest)
	}
	return rest[:end]
}

func hashesBSpecialChecksum(kind string, data []byte) (string, error) {
	switch kind {
	case "adler32":
		return fmt.Sprintf("%08x", hashesBAdler32(data)), nil
	case "fletcher8", "fletcher16", "fletcher32", "fletcher64":
		bits := map[string]int{"fletcher8": 8, "fletcher16": 16, "fletcher32": 32, "fletcher64": 64}[kind]
		return hashesBFletcher(bits, data), nil
	default:
		return "", fmt.Errorf("unknown checksum %q", kind)
	}
}

func hashesBAdler32(data []byte) uint32 {
	const mod = 65521
	var a, b uint32 = 1, 0
	for _, v := range data {
		a = (a + uint32(v)) % mod
		b = (b + a) % mod
	}
	return b<<16 | a
}

func hashesBFletcher(bits int, data []byte) string {
	word := bits / 16
	if bits == 8 {
		word = 1
	}
	half := uint(bits / 2)
	mod := uint64(1)<<half - 1
	var a, b uint64
	for i := 0; i < len(data); i += word {
		var v uint64
		for j := 0; j < word && i+j < len(data); j++ {
			v |= uint64(data[i+j]) << uint(8*j)
		}
		a = (a + v) % mod
		b = (b + a) % mod
	}
	return fmt.Sprintf("%0*x", bits/4, b<<half|a)
}
