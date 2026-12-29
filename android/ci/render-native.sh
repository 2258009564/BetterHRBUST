#!/usr/bin/env bash
# Ephemeral AOSP emulator ONLY. Do not invoke on a user's connected phone.
set -euo pipefail
: "${ANDROID_SERIAL:?Emulator runner must select its device}" "${BTH_NATIVE_OUT:?Output directory required}"
[[ "$ANDROID_SERIAL" =~ ^emulator-[0-9]+$ ]]
pkg='com.glassous.betterhrbust.debug.widgetpreview'
test_runner="$pkg.test/androidx.test.runner.AndroidJUnitRunner"
out="$BTH_NATIVE_OUT"
diag="$out/diagnostics"
mkdir -p "$diag"
qemu="$(adb shell getprop ro.kernel.qemu | tr -d '\r')"
[[ "$qemu" == 1 || "$(adb shell getprop ro.boot.qemu | tr -d '\r')" == 1 ]]
[[ "$(adb shell getprop ro.build.version.sdk | tr -d '\r')" == 36 ]]

# No Wi-Fi/campus credentials, no external network; loopback remains available
# for LiveGuideDeviceTest's local HTTP fixture. AOSP default (not Google Play)
# permits adb root. Fail closed if either IPv4 or IPv6 isolation cannot be installed.
adb root
adb wait-for-device
[[ "$(adb shell id -u | tr -d '\r')" == 0 ]]
adb shell iptables -I OUTPUT 1 '!' -o lo -j REJECT
adb shell ip6tables -I OUTPUT 1 '!' -o lo -j REJECT
check_offline() {
    adb shell iptables -C OUTPUT '!' -o lo -j REJECT
    adb shell ip6tables -C OUTPUT '!' -o lo -j REJECT
}
check_offline

# Capture logcat after a failure; emulator-runner cleans up the VM afterwards.
trap 'rc=$?; if (( rc != 0 )); then adb logcat -d -t 1500 > "$diag/logcat-tail.txt" || true; fi' EXIT
adb install -t "$out/apks/betterhrbust-debug-widgetpreview.apk"
adb install -t "$out/apks/betterhrbust-debug-widgetpreview-androidTest.apk"

# AOSP settings are used only on this disposable emulator.
adb shell input keyevent KEYCODE_WAKEUP
adb shell wm dismiss-keyguard
adb shell settings put system screen_off_timeout 1800000

run_test() {
    local log="$1" klass="$2"
    shift 2
    adb shell am instrument -w -r -e class "$klass" "$@" "$test_runner" \
        | tr -d '\r' | tee "$log" || return 1
    # adb exits 0 even on many JUnit failures or assumption violations.
    grep -Eq '^OK \(1 test\)$' "$log" || return 1
    grep -Eq '^INSTRUMENTATION_CODE: -1$' "$log" || return 1
    if grep -Eq 'FAILURES!!!|INSTRUMENTATION_FAILED|INSTRUMENTATION_STATUS_CODE: -[234]' "$log"; then
        return 1
    fi
    return 0
}

configure_display() {
    local size="$1" density="$2" font="$3"
    adb shell wm size "$size"
    adb shell wm density "$density"
    adb shell settings put system font_scale "$font"
    adb shell wm size
    adb shell wm density
    adb shell settings get system font_scale
}

class='com.glassous.betterhrbust.CiNativeScreenshotTest#captureCoreScreens'
for profile in phone narrow-large-text; do
    if [[ "$profile" == phone ]]; then
        size=1080x2400; density=420; font=1.0
    else
        size=720x1600; density=360; font=1.5
    fi
    mkdir -p "$diag/$profile"
    configure_display "$size" "$density" "$font" > "$diag/$profile/display.txt"
    for theme in light dark; do
        dest="$diag/$profile/$theme"
        mkdir -p "$dest"
        check_offline
        adb shell pm clear "$pkg" | grep -q Success
        # Must start with a blank app, no real login, or previously seeded data.
        # The test asserts the preview suffix, blank credentials and empty OAuth key.
        status=0
        run_test "$dest/instrumentation.txt" "$class" -e theme "$theme" || status=$?
        # Pull the partial set on failure too; a new application data clear
        # before each run makes stale success impossible.
        adb pull "/sdcard/Android/data/$pkg/files/ci-native-previews/." "$dest" || status=1
        (( status == 0 )) || exit "$status"
        python3 android/ci/verify-native-png.py "$dest" "$size"
    done
done

if [[ "${BTH_CHECK_GUIDE:-false}" == true ]]; then
    guide="$diag/first-run-guide"
    mkdir -p "$guide"
    configure_display 1080x2400 420 1.0 > "$guide/display.txt"
    check_offline
    adb shell pm clear "$pkg" | grep -q Success
    # System permission page is genuine; fixture intercepts all academic endpoints.
    status=0
    run_test "$guide/instrumentation.txt" \
        'com.glassous.betterhrbust.LiveGuideDeviceTest#firstLoginRetryAndWalkRealPages' || status=$?
    adb pull "/sdcard/Android/data/$pkg/files/live-guide-checks/." "$guide" || status=1
    (( status == 0 )) || exit "$status"
    # The guide test may change and add PNGs, but a nonempty successful set is required.
    python3 android/ci/verify-native-png.py "$guide" 1080x2400 --guide
fi

# Only promote verified output after every selected page/profile passed.
mkdir -p "$out/verified"
cp -R "$diag"/. "$out/verified/"
printf 'GitHub commit: %s\nDevice: AOSP Android 36 x86_64 emulator\nData: synthetic, IPv4/IPv6 egress blocked\n' \
    "${GITHUB_SHA:-local}" > "$out/verified/source.txt"
