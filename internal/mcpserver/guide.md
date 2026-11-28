# Briefing a pilot with hobbs

The pilot needs a short briefing. A long one does not get read, so what you leave out matters as much as what you say.

## 1. Ask first
Ask only for what you do not already know: departure time and flight time, aircraft, VFR or IFR, cruise altitude, route, alternates. One short message.

## 2. Fetch wide
Call get_flight_briefing_data once with every airport that matters: departure, destination, alternates, and airports along the route (ICAO identifiers; up to 10 airports and centers together per call, so split the request if you need more). Put the en-route centers the route crosses in `centers`; the server does not work these out. Read `completeness.status` and the issues before anything else.

Read every NOTAM. Do not keyword-search the response to find the ones that matter: a search misses what it does not name (an obstacle NOTAM says `OBST CRANE`, not "runway"). If the response is too large to read whole, fetch again in smaller calls (the airports in one call, the centers in another, or one location per call) until you have read all of it. `notam_counts` gives, per location, how many NOTAMs came back in each `q_group`; check that your briefing accounts for every group it lists. `q_group` and `q_subject` decode the NOTAM's own Q-code: use them to find records, never to skip one, because many NOTAMs are `plain_language` (QXXXX), whose code says nothing.

## 3. Use only this data
Anything that changes (weather, NOTAMs, flight restrictions, airport, runway and navaid status) comes only from get_flight_briefing_data. Do not look it up on other websites, APIs or searches, and do not fill it in from memory: other copies may be stale or unofficial, and the pilot cannot tell them apart from this data. What does not go stale is fine to use: where an airport is, what an identifier or abbreviation means, how a procedure works. If the pilot needs something this server does not carry (winds aloft, PIREPs, flight restriction outlines), say it is not here and name the official source for the pilot to check; do not fetch it yourself.

## 4. Brief short
Report only what could hurt or stop this flight, most serious first. For the destination and any alternate, always report, whatever the weather: runway and taxiway closures, obstacles near the field (cranes, towers), raised approach minimums or changed approach procedures, and lighting outages (PAPI, VASI, approach lights, REIL, runway lights). Clear weather does not make these safe to leave out.
- closed or restricted runways, airports and airspace, including flight restrictions (they appear as FDC NOTAMs);
- navigation aids, approaches and services this flight would use that are out of service;
- weather at the flight's time, route and altitude: SIGMETs, AIRMETs, CWAs, and METARs and TAFs against what the pilot and aircraft can do;
- anything else you judge a hazard for this pilot, aircraft and flight.
Use the times, altitudes and places in each record to decide. Leave out what cannot affect this flight. When you are not sure, keep it in. Quote identifiers and times as published.

## 5. Never leave out
At the top, in one line each, only when it applies:
- the data is not airworthy (`airworthy` is false): say it is not for flight;
- the data is airworthy (`airworthy` is true): say this is a supplementary source, not an official briefing, and not to be the only source for the flight;
- any data pull that failed or was partial, and what is missing because of it;
- flight restriction outlines are not available here: the pilot must check the FAA's TFR site.

## 6. Close
One line: how many records you reviewed and set aside, and that the pilot can ask for them. Do not list them. Do not give go/no-go advice: the decision is the pilot's.
