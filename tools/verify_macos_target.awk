# Validate the minimum target reported by otool -l for one Mach-O slice.
/^Load command [0-9]+$/ { command = "" }
$1 == "cmd" {
    command = $2
    if (command == "LC_BUILD_VERSION" || command ~ /^LC_VERSION_MIN_/) {
        targets++
        target = command
    }
}
command == "LC_BUILD_VERSION" && $1 == "platform" {
    platform = tolower($2)
    platforms++
}
(command == "LC_BUILD_VERSION" && $1 == "minos") ||
(command == "LC_VERSION_MIN_MACOSX" && $1 == "version") {
    minimum = $2
    versions++
}
END {
    macos = target == "LC_VERSION_MIN_MACOSX" ||
        (target == "LC_BUILD_VERSION" && platforms == 1 &&
         (platform == "1" || platform == "macos"))
    if (targets != 1 || !macos || versions != 1 || minimum !~ /^11\.0(\.0)?$/) {
        printf "%s 的最低部署目標須為 macOS 11.0（%s %s %s）\n", \
            arch, target, platform, minimum > "/dev/stderr"
        exit 1
    }
    print "11.0"
}
