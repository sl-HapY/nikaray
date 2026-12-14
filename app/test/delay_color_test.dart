import 'package:arman_vpn/ui/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('a delay through WARP is red only past two seconds', () {
    expect(delayColor(300), StatusColors.good);
    expect(delayColor(1500), StatusColors.bad);
    expect(delayColor(1500, throughWarp: true), StatusColors.busy);
    expect(delayColor(1999, throughWarp: true), StatusColors.busy);
    expect(delayColor(2000, throughWarp: true), StatusColors.bad);
    expect(delayColor(300, throughWarp: true), StatusColors.good);
  });
}
