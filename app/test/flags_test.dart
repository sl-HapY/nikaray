import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:arman_vpn/app_settings.dart';
import 'package:arman_vpn/core/core_api.dart';
import 'package:arman_vpn/core/remote_flags.dart';
import 'package:arman_vpn/ui/widgets.dart';

/// A core that has the flag of Hong Kong only.
class _FlagCore implements CoreApi {
  final asked = <String>[];

  @override
  Future<Uint8List?> flag(String code) async {
    asked.add(code);
    return code == 'hk'
        ? Uint8List.fromList(
            utf8.encode(
              '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 3">'
              '<rect width="4" height="3" fill="#239f40"/></svg>',
            ),
          )
        : null;
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

void main() {
  test('every language has a flag the app carries', () {
    for (final code in AppSettings.supportedLanguages) {
      final flag = languageFlags[code];
      expect(flag, isNotNull, reason: code);
      expect(bundledFlags, contains(flag), reason: code);
      expect(File('assets/flags/$flag.svg').existsSync(), isTrue, reason: flag);
    }
  });

  test('the app carries exactly the flags it lists', () {
    final files = {
      for (final f in Directory('assets/flags').listSync())
        if (f.path.endsWith('.svg'))
          f.uri.pathSegments.last.replaceAll('.svg', ''),
    };
    expect(files, bundledFlags);
  });

  testWidgets('a flag the app lacks comes from the core, once', (tester) async {
    final core = _FlagCore();
    RemoteFlags.use(core);
    Widget flags() => const MaterialApp(
      home: Row(
        children: [
          CountryFlag(code: 'NL'),
          CountryFlag(code: 'HK'),
          CountryFlag(code: 'ZZ'),
        ],
      ),
    );
    await tester.pumpWidget(flags());
    await tester.pumpAndSettle();

    // Carried: not asked; Hong Kong from the core; none for ZZ: its code.
    expect(core.asked, ['hk', 'zz']);
    expect(find.byType(SvgPicture), findsNWidgets(2));
    expect(find.text('ZZ'), findsOneWidget);

    await tester.pumpWidget(flags());
    await tester.pumpAndSettle();
    expect(core.asked, ['hk', 'zz'], reason: 'asked once per run');
  });
}
