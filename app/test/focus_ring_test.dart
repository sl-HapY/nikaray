import 'package:arman_vpn/ui/focus_ring.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  testWidgets('the ring shows while keys move the focus, not after a touch', (
    tester,
  ) async {
    final ring = find.byKey(const ValueKey('focus-ring'));
    await tester.pumpWidget(
      MaterialApp(
        home: FocusRing(
          child: Scaffold(
            body: Column(
              children: [
                FilledButton(onPressed: () {}, child: const Text('One')),
                FilledButton(onPressed: () {}, child: const Text('Two')),
              ],
            ),
          ),
        ),
      ),
    );
    expect(ring, findsNothing);

    // A remote's arrow: the focus moves, and the ring shows.
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pumpAndSettle();
    expect(FocusManager.instance.primaryFocus?.context?.widget, isNotNull);
    expect(ring, findsOneWidget);

    // A touch hides it.
    await tester.tap(find.text('Two'));
    await tester.pumpAndSettle();
    expect(ring, findsNothing);

    // Typing letters does not bring it back.
    await tester.sendKeyEvent(LogicalKeyboardKey.keyA);
    await tester.pumpAndSettle();
    expect(ring, findsNothing);
  });

  // On a TV, Stop turned into the wider Test real delay under the focus,
  // and the ring stayed the size of Stop.
  testWidgets('the ring follows a focused control that changes size', (
    tester,
  ) async {
    final label = ValueNotifier('Stop');
    addTearDown(label.dispose);
    await tester.pumpWidget(
      MaterialApp(
        // Around the pages, as in the app: they paint in layers of their
        // own, so the button painting again does not paint the ring.
        builder: (context, child) => FocusRing(atStart: true, child: child!),
        home: Scaffold(
          body: Center(
            child: ValueListenableBuilder(
              valueListenable: label,
              builder: (context, text, _) => FilledButton(
                autofocus: true,
                onPressed: () {},
                child: Text(text),
              ),
            ),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    Rect around() => FocusManager.instance.primaryFocus!.rect.inflate(4);
    final before = around();
    expect(debugFocusRingDrawn, before);

    // The focus stays; only the control under it grows.
    label.value = 'Test real delay';
    await tester.pumpAndSettle();
    final after = around();
    expect(after.width, greaterThan(before.width));
    expect(debugFocusRingDrawn, after, reason: 'the ring stayed behind');
  });
}
