# Session 0006 — USGS Alerting Source Decision

## User

so USGS earthquake data is worldwide, right?
that seems nice because then geographics can be a filtering property.. and attribution is totally fine.. also documenting the non US caveat I think is acceptable here this is a job interview task not a production app...

## Assistant

Yes. **USGS earthquake feeds cover earthquakes worldwide**, not just the United States. The USGS GeoJSON feed options include global feeds, so geographic filtering—by coordinates, radius, or region—can be a meaningful subscription property. The caveat is that the catalog is USGS’s global earthquake reporting, not a guarantee of uniform detection or completeness everywhere.

And agreed: for an interview task, the US public-domain status plus clear attribution and a documented non-US jurisdiction caveat is a reasonable, transparent basis. We should state it as a scoped implementation assumption, not claim universal legal clearance.

I’d lock **USGS Earthquakes** as the primary source and record the decision:

- Worldwide USGS earthquake feed; geography is a subscription filter.
- Attribute USGS and link to the source event.
- Document the US public-domain basis and non-US caveat.
- Treat feed polling and event deduplication as source-adapter responsibilities.
- Use generated demo events only as clearly labeled test fixtures, not as live alerts.

That gives us a legitimate, geographically filterable live source with a useful event stream for the demo.

## User

lets go with USGS earthquake as our alerting source then. lets create an artifact markdown from this and also a session transcript

so I need this two spearate documents represented here as markdown source
