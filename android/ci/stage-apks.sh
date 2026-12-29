#!/usr/bin/env bash
# Called from the repository root after :app:assembleDebug and :app:assembleDebugAndroidTest.
set -euo pipefail
shopt -s nullglob
out="${1:?artifact output directory required}"
app=(android/app/build/outputs/apk/debug/*.apk)
test_apk=(android/app/build/outputs/apk/androidTest/debug/*.apk)
if (( ${#app[@]} != 1 || ${#test_apk[@]} != 1 )); then
    echo 'Expected precisely one app APK and one test APK' >&2
    exit 1
fi
pkg='com.glassous.betterhrbust.debug.widgetpreview'
analyzer="$ANDROID_HOME/cmdline-tools/24.0/bin/apkanalyzer"
# Never accidentally install or publish the ordinary debug or release APK.
[[ "$("$analyzer" manifest application-id "${app[0]}")" == "$pkg" ]]
[[ "$("$analyzer" manifest application-id "${test_apk[0]}")" == "$pkg.test" ]]
mkdir -p "$out/apks"
cp "${app[0]}" "$out/apks/betterhrbust-debug-widgetpreview.apk"
cp "${test_apk[0]}" "$out/apks/betterhrbust-debug-widgetpreview-androidTest.apk"
