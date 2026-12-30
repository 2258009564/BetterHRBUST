#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/../.." && pwd)"
: "${SWIFTSOUP_PATH:?Set SWIFTSOUP_PATH to a local SwiftSoup checkout}"
SWIFTSOUP_PATH="$(cd "$SWIFTSOUP_PATH" && pwd)"
export SWIFTSOUP_PATH
temp="$(mktemp -d)"
trap 'rm -rf "$temp"' EXIT
mkdir -p "$temp/Sources/AccountCacheParity"
cat > "$temp/Package.swift" <<'SWIFT'
// swift-tools-version:5.9
import PackageDescription
import Foundation
let package = Package(name: "AccountCacheParity", dependencies: [.package(name:"SwiftSoup",path:ProcessInfo.processInfo.environment["SWIFTSOUP_PATH"]!)],
    targets:[.executableTarget(name:"AccountCacheParity",dependencies:[.product(name:"SwiftSoup",package:"SwiftSoup")])])
SWIFT
for f in AcademicParsers Models GpaCalculator TimetableLogic TimetableScope AcademicAccountCache OfficialScheduleChanges GradeForecast;do
    cp "$root/ios/BetterHRBUST/Core/$f.swift" "$temp/Sources/AccountCacheParity/$f.swift"
done
python3 - "$root/ios/scripts/TimetableScopeAppFixture.swift" "$root/ios/scripts/AcademicAccountCacheAppParity.swift" "$temp/template.swift" <<'PY'
from pathlib import Path
import sys
base=Path(sys.argv[1]).read_text().split("@main struct TimetableScopeAppParity")[0]
Path(sys.argv[3]).write_text(base+Path(sys.argv[2]).read_text())
PY
python3 "$root/ios/scripts/extract-timetable-scope.py" "$root/ios/BetterHRBUST/App/AppState.swift" "$root/ios/BetterHRBUST/Core/KeychainStore.swift" "$temp/template.swift" "$temp/Sources/AccountCacheParity/AccountCacheParity.swift"
swift run --package-path "$temp" --jobs 2 AccountCacheParity "$temp/cache" "$root/shared/school-calendar.json"
