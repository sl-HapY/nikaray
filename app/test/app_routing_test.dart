import 'package:flutter_test/flutter_test.dart';
import 'package:arman_vpn/core/android_core.dart';

AppRouting routing() => AppRouting(
  onlyChosen: false,
  bypass: {'my.bank'},
  only: {},
  suggested: {'ir.bale', 'cab.snapp.passenger'},
);

void main() {
  test('the count is of the chosen apps on the phone, as the page shows', () {
    final r = AppRouting(
      onlyChosen: false,
      bypass: {'my.bank', 'ir.bale', 'gone.app', 'old.suggested'},
      only: {'org.telegram', 'gone.too'},
      suggested: {},
      missing: {'gone.app', 'old.suggested', 'gone.too'},
    );
    expect(r.chosenCount, 2);
    // Still kept: a reinstalled app is chosen again.
    expect(r.checked('gone.app'), isTrue);
    expect(r.chosenPackages, contains('gone.app'));
    r.onlyChosen = true;
    expect(r.chosenCount, 1);
  });

  test('suggested apps are not forced; the button selects them', () {
    final r = routing();
    // Only what the user chose is checked.
    expect(r.checked('ir.bale'), isFalse);
    expect(r.checked('my.bank'), isTrue);

    // "Suggested apps": the installed ones are selected.
    expect(r.checkSuggested(['ir.bale', 'org.telegram']), 1);
    expect(r.checked('ir.bale'), isTrue);
    expect(r.checked('cab.snapp.passenger'), isFalse); // not installed
    expect(r.checkSuggested(['ir.bale']), 0);

    // The user may uncheck one, and it stays unchecked: the phone does not
    // check it again by itself (CoreService.suggest).
    r.toggle('ir.bale', false);
    expect(r.checked('ir.bale'), isFalse);
    expect(r.declined, {'ir.bale'});
    // An app of the user's own is not "declined" when unchecked.
    r.toggle('my.bank', false);
    expect(r.declined, {'ir.bale'});
    // Checked again, by hand or with the button, it is the user's again.
    r.toggle('ir.bale', true);
    expect(r.declined, isEmpty);
    r.toggle('ir.bale', false);
    expect(r.checkSuggested(['ir.bale']), 1);
    expect(r.declined, isEmpty);
  });

  test('proxy selected apps keeps its own choice', () {
    final r = routing()..onlyChosen = true;
    expect(r.checked('my.bank'), isFalse);
    r.toggle('org.telegram', true);
    expect(r.only, {'org.telegram'});
    expect(r.bypass, {'my.bank'});
  });

  test('the home page calls only the apps that use the VPN selected', () {
    // The region's apps checked by themselves bypass the VPN: all the
    // others use it, which is not "Selected apps".
    final r = routing();
    expect(r.homeMode(enabled: true), 'bypass');
    expect(r.homeMode(enabled: false), 'all');
    r.onlyChosen = true;
    expect(r.homeMode(enabled: true), 'selected');
    expect(r.chosenCount, 0);
    r.onlyChosen = false;
    r.toggle('my.bank', false);
    expect(r.homeMode(enabled: true), 'bypass');
  });

  test('the key changes with the choice', () {
    final r = routing();
    final before = r.key;
    r.toggle('org.telegram', true);
    expect(r.key, isNot(before));
  });
}
