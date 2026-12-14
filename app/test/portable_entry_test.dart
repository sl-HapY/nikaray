import 'dart:io';

import 'package:arman_vpn/desktop/portable_entry.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  late Directory home;
  late PortableEntry entry;

  setUp(() {
    home = Directory.systemTemp.createTempSync('portable-entry');
    final bundle = Directory('${home.path}/mount/arman-vpn/data')
      ..createSync(recursive: true);
    File('${bundle.path}/app_icon.png').writeAsBytesSync([1, 2, 3]);
    entry = PortableEntry(
      program: '/home/u/Apps/Arman VPN.AppImage',
      bundleIcon: '${bundle.path}/app_icon.png',
      dataHome: '${home.path}/share',
      systemData: '${home.path}/usr/share',
    );
  });
  tearDown(() => home.deleteSync(recursive: true));

  test('the menu gets an entry that starts the AppImage, with its icon', () async {
    expect(await entry.apply(), entry.icon);
    expect(File(entry.icon).readAsBytesSync(), [1, 2, 3]);
    final text = File(entry.entry).readAsStringSync();
    expect(text, contains('Exec="/home/u/Apps/Arman VPN.AppImage"\n'));
    expect(text, contains('Icon=${entry.icon}\n'));
    expect(text, contains('StartupWMClass=com.arman.firefoxvpn\n'));
  });

  test('a moved AppImage is followed at its next start', () async {
    await entry.apply();
    final moved = PortableEntry(
      program: '/home/u/Downloads/Arman.AppImage',
      bundleIcon: entry.bundleIcon,
      dataHome: entry.dataHome,
      systemData: entry.systemData,
    );
    await moved.apply();
    expect(
      File(entry.entry).readAsStringSync(),
      contains('Exec="/home/u/Downloads/Arman.AppImage"\n'),
    );
  });

  test('beside an installed copy no second entry is added', () async {
    await entry.apply();
    File(entry.installedEntry).writeAsStringSync('[Desktop Entry]\n');
    expect(await entry.apply(), entry.icon);
    expect(File(entry.entry).existsSync(), isFalse);
  });

  test('beside a copy a .deb or .rpm installed no second entry is added', () async {
    await entry.apply();
    File(entry.packageEntry)
      ..parent.createSync(recursive: true)
      ..writeAsStringSync('[Desktop Entry]\n');
    await entry.apply();
    expect(File(entry.entry).existsSync(), isFalse);
  });

  // The archive unpacked and run where it is: without an entry GNOME showed
  // "Com.arman.firefoxvpn" and a cog for the window.
  test('a folder run where it was unpacked gets an entry too', () async {
    final folder = PortableEntry(
      program: '/home/u/arman-vpn/arman-vpn',
      bundleIcon: entry.bundleIcon,
      dataHome: entry.dataHome,
      systemData: entry.systemData,
    );
    expect(await folder.apply(), folder.icon);
    final text = File(folder.entry).readAsStringSync();
    expect(text, contains('Exec="/home/u/arman-vpn/arman-vpn"\n'));
    expect(text, contains('Name=Arman VPN\n'));
    expect(text, contains('StartupWMClass=com.arman.firefoxvpn\n'));
  });

  test('a path is quoted as the Exec key needs', () {
    expect(PortableEntry.execArg('/a b/x.AppImage'), '"/a b/x.AppImage"');
    expect(PortableEntry.execArg(r'/a"$`\/x'), r'"/a\\"\\$\\`\\\\/x"');
    expect(PortableEntry.execArg('/100%/x'), '"/100%%/x"');
  });
}
