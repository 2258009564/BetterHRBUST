#!/usr/bin/env bash
# Offline replay using an already downloaded SwiftSoup source. Optional TMPDIR controls scratch storage.
set -euo pipefail
root="$(cd "$(dirname "$0")/../.." && pwd)"
: "${SWIFTSOUP_PATH:?Set SWIFTSOUP_PATH to a local SwiftSoup 2.15.1 checkout}"
SWIFTSOUP_PATH="$(cd "$SWIFTSOUP_PATH" && pwd)"
export SWIFTSOUP_PATH
temp="$(mktemp -d)"
trap 'rm -rf "$temp"' EXIT
mkdir -p "$temp/Sources/TimetableScopeParity" "$temp/Sources/TimetableScopeAppParity" "$temp/Sources/OfficialScheduleParity" "$temp/Sources/StudyRecommendationParity" "$temp/Sources/StudyClassroomAppParity"
cat > "$temp/Package.swift" <<'SWIFT'
// swift-tools-version:5.9
import PackageDescription
import Foundation
let package = Package(
    name: "TimetableScopeParity",
    dependencies: [.package(name: "SwiftSoup", path: ProcessInfo.processInfo.environment["SWIFTSOUP_PATH"]!)],
    targets: [
        .executableTarget(name: "TimetableScopeParity", dependencies: [.product(name: "SwiftSoup", package: "SwiftSoup")]),
        .executableTarget(name: "TimetableScopeAppParity", dependencies: [.product(name: "SwiftSoup", package: "SwiftSoup")]),
        .executableTarget(name: "OfficialScheduleParity", dependencies: [.product(name: "SwiftSoup", package: "SwiftSoup")]),
        .executableTarget(name: "StudyRecommendationParity", dependencies: [.product(name: "SwiftSoup", package: "SwiftSoup")]),
        .executableTarget(name: "StudyClassroomAppParity", dependencies: [.product(name: "SwiftSoup", package: "SwiftSoup")])
    ]
)
SWIFT
for f in AcademicParsers Models GpaCalculator TimetableLogic TimetableScope OfficialScheduleChanges StudyRecommendations; do
    cp "$root/ios/BetterHRBUST/Core/$f.swift" "$temp/Sources/TimetableScopeParity/$f.swift"
    cp "$root/ios/BetterHRBUST/Core/$f.swift" "$temp/Sources/TimetableScopeAppParity/$f.swift"
    cp "$root/ios/BetterHRBUST/Core/$f.swift" "$temp/Sources/OfficialScheduleParity/$f.swift"
    cp "$root/ios/BetterHRBUST/Core/$f.swift" "$temp/Sources/StudyRecommendationParity/$f.swift"
    cp "$root/ios/BetterHRBUST/Core/$f.swift" "$temp/Sources/StudyClassroomAppParity/$f.swift"
done
cp "$root/ios/scripts/TimetableScopeParity.swift" "$temp/Sources/TimetableScopeParity/TimetableScopeParity.swift"
swift run --package-path "$temp" --jobs 2 TimetableScopeParity \
    "$root/shared/testdata/academic-term-scope.json" "$root/shared/school-calendar.json" \
    "$root/android/app/src/test/resources/fixtures/0032-timetable.student.html"
python3 "$root/ios/scripts/extract-timetable-scope.py" \
    "$root/ios/BetterHRBUST/App/AppState.swift" "$root/ios/BetterHRBUST/Core/KeychainStore.swift" \
    "$root/ios/scripts/TimetableScopeAppFixture.swift" "$temp/Sources/TimetableScopeAppParity/TimetableScopeAppParity.swift"
swift run --package-path "$temp" --jobs 2 TimetableScopeAppParity "$temp/cache" "$root/shared/school-calendar.json"
cp "$root/ios/scripts/OfficialScheduleParity.swift" "$temp/Sources/OfficialScheduleParity/OfficialScheduleParity.swift"
swift run --package-path "$temp" --jobs 2 OfficialScheduleParity "$root/shared/testdata/official-schedule-changes.json"

cp "$root/ios/scripts/StudyRecommendationParity.swift" "$temp/Sources/StudyRecommendationParity/StudyRecommendationParity.swift"
swift run --package-path "$temp" --jobs 2 StudyRecommendationParity "$root/shared/testdata/study-windows.json" "$root/shared/school-calendar.json" "$root/android/app/src/test/resources/fixtures/0043-classroom.week.html"
python3 "$root/ios/scripts/extract-study-classrooms.py" "$root/ios/BetterHRBUST/App/AppState.swift" "$root/ios/scripts/StudyClassroomAppFixture.swift" "$temp/Sources/StudyClassroomAppParity/StudyClassroomAppParity.swift"
swift run --package-path "$temp" --jobs 2 StudyClassroomAppParity "$root/android/app/src/test/resources/fixtures/0043-classroom.week.html"
