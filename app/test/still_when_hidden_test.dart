import 'package:arman_vpn/ui/still_when_hidden.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  // A window in the tray or minimized animates nothing: the connecting arc
  // kept a laptop's GPU busy for a window nobody saw.
  testWidgets('animations stop while the window cannot be seen', (
    tester,
  ) async {
    late BuildContext inside;
    await tester.pumpWidget(
      StillWhenHidden(
        child: Builder(
          builder: (context) {
            inside = context;
            return const SizedBox();
          },
        ),
      ),
    );
    bool running() => TickerMode.valuesOf(inside).enabled;
    expect(running(), isTrue);

    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.hidden);
    await tester.pump();
    expect(running(), isFalse);

    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    await tester.pump();
    expect(running(), isTrue, reason: 'a window without the focus is seen');

    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
    await tester.pump();
    expect(running(), isTrue);
  });
}
