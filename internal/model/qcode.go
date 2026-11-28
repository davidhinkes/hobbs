package model

import "strings"

// Q-code decoding (since 2026-11-28, issue #19).
//
// An ICAO NOTAM Q-code is five letters: Q, a two-letter subject and a
// two-letter condition (QOBXX: subject OB, obstacle). The subject's first
// letter names its group. DecodeQCode turns the subject into a group and a
// subject name from the ICAO NOTAM code table (ICAO Doc 8126, transcribed
// here; the condition is not decoded). It describes what a NOTAM is about, as
// its own originator coded it; it says nothing about whether it matters.
//
// The decoding is a label, never a filter: the code itself is kept in QCode,
// a subject missing from the table is flagged (Q_CODE_UNDECODED), and many
// NOTAMs carry QXXXX (plain language), whose code says nothing. A NOTAM must
// never be skipped because of its group.

// The Q-code groups, by the subject's first letter.
const (
	QGroupAirspaceOrganization = "airspace_organization"     // A
	QGroupCommunications       = "communications_and_radar"  // C
	QGroupFacilities           = "facilities_and_services"   // F
	QGroupGNSS                 = "gnss_services"             // G
	QGroupILSMLS               = "ils_and_mls"               // I
	QGroupChecklist            = "checklist"                 // K
	QGroupLighting             = "lighting"                  // L
	QGroupMovementArea         = "movement_and_landing_area" // M
	QGroupNavaids              = "navigation_facilities"     // N
	QGroupOtherInformation     = "other_information"         // O (obstacles, obstacle lights, ...)
	QGroupProcedures           = "air_traffic_procedures"    // P
	QGroupRestrictions         = "airspace_restrictions"     // R
	QGroupATS                  = "air_traffic_services"      // S
	QGroupWarnings             = "navigation_warnings"       // W
	QGroupPlainLanguage        = "plain_language"            // X (QXXXX: the code says nothing)
)

var qGroups = map[byte]string{
	'A': QGroupAirspaceOrganization, 'C': QGroupCommunications, 'F': QGroupFacilities,
	'G': QGroupGNSS, 'I': QGroupILSMLS, 'K': QGroupChecklist, 'L': QGroupLighting,
	'M': QGroupMovementArea, 'N': QGroupNavaids, 'O': QGroupOtherInformation,
	'P': QGroupProcedures, 'R': QGroupRestrictions, 'S': QGroupATS,
	'W': QGroupWarnings, 'X': QGroupPlainLanguage,
}

// qSubjects is the ICAO subject table. A subject missing here is flagged,
// never guessed.
var qSubjects = map[string]string{
	// A: airspace organization
	"AA": "minimum altitude", "AC": "control zone", "AD": "air defence identification zone",
	"AE": "control area", "AF": "flight information region", "AH": "upper control area",
	"AL": "minimum usable flight level", "AN": "area navigation route", "AO": "oceanic control area",
	"AP": "reporting point", "AR": "ATS route", "AT": "terminal control area",
	"AU": "upper flight information region", "AV": "upper advisory area",
	"AX": "significant point", "AZ": "aerodrome traffic zone",
	// C: communications and radar
	"CA": "air/ground facility", "CB": "ADS-B", "CC": "ADS-C", "CD": "CPDLC",
	"CE": "en-route surveillance radar", "CG": "ground controlled approach system",
	"CL": "SELCAL", "CM": "surface movement radar", "CP": "precision approach radar",
	"CR": "surveillance radar element of PAR", "CS": "secondary surveillance radar",
	"CT": "terminal area surveillance radar",
	// F: facilities and services
	"FA": "aerodrome", "FB": "friction measuring device", "FC": "ceiling measurement equipment",
	"FD": "docking system", "FE": "oxygen", "FF": "fire fighting and rescue",
	"FG": "ground movement control", "FH": "helicopter alighting area/platform",
	"FI": "aircraft de-icing", "FJ": "oils", "FL": "landing direction indicator",
	"FM": "meteorological service", "FO": "fog dispersal system", "FP": "heliport",
	"FS": "snow removal equipment", "FT": "transmissometer", "FU": "fuel availability",
	"FW": "wind direction indicator", "FZ": "customs/immigration",
	// G: GNSS services
	"GA": "GNSS airfield-specific operations", "GW": "GNSS area-wide operations",
	// I: ILS and MLS
	"IC": "instrument landing system", "ID": "DME associated with ILS", "IG": "glide path (ILS)",
	"II": "inner marker (ILS)", "IL": "localizer (ILS)", "IM": "middle marker (ILS)",
	"IN": "localizer (not associated with ILS)", "IO": "outer marker (ILS)",
	"IS": "ILS category I", "IT": "ILS category II", "IU": "ILS category III",
	"IW": "microwave landing system", "IX": "locator, outer (ILS)", "IY": "locator, middle (ILS)",
	// K: checklist
	"KK": "checklist",
	// L: lighting
	"LA": "approach lighting system", "LB": "aerodrome beacon", "LC": "runway centre line lights",
	"LD": "landing direction indicator lights", "LE": "runway edge lights",
	"LF": "sequenced flashing lights", "LG": "pilot-controlled lighting",
	"LH": "high intensity runway lights", "LI": "runway end identifier lights",
	"LJ": "runway alignment indicator lights", "LK": "category II components of approach lighting system",
	"LL": "low intensity runway lights", "LM": "medium intensity runway lights",
	"LP": "precision approach path indicator (PAPI)", "LR": "all landing area lighting facilities",
	"LS": "stopway lights", "LT": "threshold lights", "LU": "helicopter approach path indicator",
	"LV": "visual approach slope indicator system", "LW": "heliport lighting",
	"LX": "taxiway centre line lights", "LY": "taxiway edge lights", "LZ": "runway touchdown zone lights",
	// M: movement and landing area
	"MA": "movement area", "MB": "bearing strength", "MC": "clearway", "MD": "declared distances",
	"MG": "taxiing guidance system", "MH": "runway arresting gear", "MK": "parking area",
	"MM": "daylight markings", "MN": "apron", "MO": "stop bars", "MP": "aircraft stands",
	"MR": "runway", "MS": "stopway", "MT": "threshold", "MU": "runway turning bay",
	"MW": "strip/shoulder", "MX": "taxiway", "MY": "rapid exit taxiway",
	// N: navigation facilities
	"NA": "all radio navigation facilities", "NB": "non-directional radio beacon",
	"ND": "distance measuring equipment", "NF": "fan marker", "NL": "locator",
	"NM": "VOR/DME", "NN": "TACAN", "NT": "VORTAC", "NV": "VOR", "NX": "direction finding station",
	// O: other information
	"OA": "aeronautical information service", "OB": "obstacle", "OE": "aircraft entry requirements",
	"OL": "obstacle lights", "OR": "rescue coordination centre",
	// P: air traffic procedures
	"PA": "standard instrument arrival", "PB": "standard VFR arrival", "PC": "contingency procedures",
	"PD": "standard instrument departure", "PE": "standard VFR departure", "PF": "flow control procedure",
	"PH": "holding procedure", "PI": "instrument approach procedure", "PK": "VFR approach procedure",
	"PL": "flight plan processing", "PM": "aerodrome operating minima", "PN": "noise operating restriction",
	"PO": "obstacle clearance altitude and height", "PR": "radio failure procedure",
	"PT": "transition altitude or transition level", "PU": "missed approach procedure",
	"PX": "minimum holding altitude", "PZ": "ADIZ procedure",
	// R: airspace restrictions
	"RA": "airspace reservation", "RD": "danger area", "RM": "military operating area",
	"RO": "overflying of", "RP": "prohibited area", "RR": "restricted area",
	"RT": "temporary restricted area",
	// S: air traffic services
	"SA": "automatic terminal information service", "SB": "ATS reporting office",
	"SC": "area control centre", "SE": "flight information service",
	"SF": "aerodrome flight information service", "SL": "flow control centre",
	"SO": "oceanic area control centre", "SP": "approach control service",
	"SS": "flight service station", "ST": "aerodrome control tower",
	"SU": "upper area control centre", "SV": "VOLMET broadcast", "SY": "upper advisory service",
	// W: navigation warnings
	"WA": "air display", "WB": "aerobatics", "WC": "captive balloon or kite",
	"WD": "demolition of explosives", "WE": "exercises", "WF": "air refuelling",
	"WG": "glider flying", "WH": "blasting", "WJ": "banner/target towing",
	"WL": "ascent of free balloon", "WM": "missile, gun or rocket firing",
	"WP": "parachute jumping, paragliding or hang gliding", "WR": "radioactive materials or toxic chemicals",
	"WS": "burning or blowing gas", "WT": "mass movement of aircraft", "WU": "unmanned aircraft",
	"WV": "formation flight", "WW": "significant volcanic activity", "WY": "aerial survey",
	"WZ": "model flying",
}

// DecodeQCode returns the group and subject name of a Q-code such as QOBXX.
// ok is false when the code is malformed, its group is unknown, or its subject
// is not in the table; group is still set when the group is known. QXXXX
// decodes to the plain_language group with no subject: the code says nothing,
// and the text must be read.
func DecodeQCode(code string) (group, subject string, ok bool) {
	c := strings.ToUpper(strings.TrimSpace(code))
	if len(c) != 5 || c[0] != 'Q' {
		return "", "", false
	}
	group, known := qGroups[c[1]]
	if !known {
		return "", "", false
	}
	if group == QGroupPlainLanguage {
		return group, "", c[1:3] == "XX"
	}
	subject, ok = qSubjects[c[1:3]]
	return group, subject, ok
}
