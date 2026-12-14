import 'dart:io';

/// The applications menu's entry of a Linux copy nothing installed: the
/// AppImage, or the archive's folder run where it was unpacked. It is what
/// `install.sh desktop` writes for an installed copy, and without one the
/// desktop knows neither the window's name nor its icon (GNOME showed
/// "Com.arman.firefoxvpn" and a cog). The entry starts [program] (the
/// AppImage file, or the folder's executable), and the icon is copied into
/// the user's icons, out of the AppImage's mount, which is gone once the
/// app quits. Each start writes them again when they changed, so a file the
/// user moved or renamed is followed; an installed copy's entry, when there
/// is one (the user's from `install.sh`, or the system's from the .deb or
/// .rpm), is left alone and none is added beside it.
class PortableEntry {
  PortableEntry({
    required this.program,
    required this.bundleIcon,
    required this.dataHome,
    this.systemData = '/usr/share',
  });

  /// For this process: the [program] that starts it, its icon in the
  /// app's folder, and `$XDG_DATA_HOME` (`~/.local/share` without it).
  factory PortableEntry.here(String program) {
    final env = Platform.environment;
    final dataHome = env['XDG_DATA_HOME'] ?? '${env['HOME'] ?? ''}/.local/share';
    return PortableEntry(
      program: program,
      bundleIcon:
          '${File(Platform.resolvedExecutable).parent.path}/data/app_icon.png',
      dataHome: dataHome,
    );
  }

  final String program;
  final String bundleIcon;
  final String dataHome;

  /// Where the .deb and .rpm put their entry (`applications/` in it).
  final String systemData;

  /// The entry `install.sh desktop` writes for an installed copy.
  String get installedEntry =>
      '$dataHome/applications/com.arman.firefoxvpn.desktop';

  /// The entry of a copy the .deb or .rpm installed.
  String get packageEntry =>
      '$systemData/applications/com.arman.firefoxvpn.desktop';

  String get entry => '$dataHome/applications/arman-vpn-portable.desktop';

  /// The icon outside the mount, for the menu, the autostart entry, and
  /// notifications.
  String get icon => '$dataHome/icons/hicolor/256x256/apps/arman-vpn.png';

  /// The entry's text.
  String get desktopFile =>
      '[Desktop Entry]\n'
      'Type=Application\n'
      'Name=Arman VPN\n'
      "Comment=Free VPN through Mozilla's servers\n"
      'Exec=${execArg(program)}\n'
      'Icon=$icon\n'
      'Terminal=false\n'
      'Categories=Network;\n'
      'StartupWMClass=com.arman.firefoxvpn\n';

  /// Writes the icon and, without an installed copy's entry, the menu
  /// entry. Returns the icon's path, or null when it could not be copied.
  Future<String?> apply() async {
    String? copied;
    try {
      final from = File(bundleIcon);
      final to = File(icon);
      final data = await from.readAsBytes();
      if (!await to.exists() || !_same(await to.readAsBytes(), data)) {
        await to.parent.create(recursive: true);
        await to.writeAsBytes(data, flush: true);
      }
      copied = icon;
    } on FileSystemException {
      // The entry still starts the app, without its icon.
    }
    try {
      final file = File(entry);
      if (await File(installedEntry).exists() ||
          await File(packageEntry).exists()) {
        if (await file.exists()) await file.delete();
        return copied;
      }
      if (!await file.exists() || await file.readAsString() != desktopFile) {
        await file.parent.create(recursive: true);
        await file.writeAsString(desktopFile, flush: true);
      }
    } on FileSystemException {
      // No menu entry; the app runs as it is.
    }
    return copied;
  }

  /// [path] as one quoted argument of a desktop entry's Exec key (the
  /// Desktop Entry Specification): `"`, `` ` ``, `$`, and `\` escaped inside
  /// the quotes, then each `\` escaped again as the key's string value
  /// needs, and `%` doubled, which would otherwise start a field code.
  static String execArg(String path) {
    final quoted = path.replaceAllMapped(
      RegExp(r'["`$\\]'),
      (m) => '\\${m[0]}',
    );
    return '"${quoted.replaceAll(r'\', r'\\').replaceAll('%', '%%')}"';
  }

  static bool _same(List<int> a, List<int> b) {
    if (a.length != b.length) return false;
    for (var i = 0; i < a.length; i++) {
      if (a[i] != b[i]) return false;
    }
    return true;
  }
}
