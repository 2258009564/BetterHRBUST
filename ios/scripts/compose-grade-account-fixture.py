#!/usr/bin/env python3
"""Run the existing grade identity scenarios through the scoped account fixture."""
from pathlib import Path
import sys

base = Path(sys.argv[1]).read_text().split("@main struct TimetableScopeAppParity")[0]
grade = Path(sys.argv[2]).read_text()
http = grade[grade.index("@MainActor final class ForecastFixtureHTTP"):grade.index("struct ForecastFixtureGateway")]
http = http.replace("ForecastFixtureHTTP", "FixtureHTTP")
# The real term-scope parser requires both selected year and selected term.
http = http.replace("<select name='term'>", "<select name='year'><option value='46' selected>年</option></select><select name='term'>")
base = base[:base.index("@MainActor final class FixtureHTTP")] + http + base[base.index("struct FixtureGateway"):]
main = grade[grade.index("@main struct GradeForecastIdentityAppChecks"):].replace("ForecastFixtureApp()", "app()")
main = main.replace("        var count=0", """        let calendar = try JSONDecoder().decode(SchoolCalendarFile.self, from: Data(contentsOf: URL(fileURLWithPath: CommandLine.arguments[2])))
        let now = ISO8601DateFormatter().date(from: "2026-12-30T04:00:00Z")!
        func app() -> FixtureAppState { FixtureAppState(now: now, calendar: calendar) }
        var count=0""", 1)
# Same-epoch calls are coalesced. A same-realm connection change creates a new
# epoch and permits the second real sync while the previous score is suspended.
main = main.replace('        changed.http.sid="303";changed.http.score="83"\n        await changed.syncAll(manual:false)',
                    '        changed.http.sid="303";changed.http.score="83"\n        changed.applyConnectionMode(.direct)\n        await changed.syncAll(manual:false)', 1)
Path(sys.argv[3]).write_text(base + main)
