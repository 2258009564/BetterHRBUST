#!/usr/bin/env python3
"""Build a Foundation harness from the actual AppState study/query and owner-scope methods."""
from pathlib import Path
import sys
app=Path(sys.argv[1]).read_text()
template=Path(sys.argv[2]).read_text()
blocks=[]
for start,end in [("    var studyPersonalSnapshot:", "    func loadEvaluations"),("    private var timetableRealm:", "    /// UI captures this scope")]:
    a=app.index(start);b=app.index(end,a)
    blocks.append(app[a:b].replace("now: Date()","now: fixtureNow"))
Path(sys.argv[3]).write_text(template.replace("// __METHODS__","\n".join(blocks)))
