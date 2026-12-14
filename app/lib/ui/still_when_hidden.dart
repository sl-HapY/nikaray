import 'package:flutter/scheduler.dart';
import 'package:material_ui/material_ui.dart';

/// Stops every animation below it while the app cannot be seen: its window
/// hidden in the tray or minimized, or the app in the background. A
/// connection that takes minutes would otherwise keep the connecting arc
/// turning, and the GPU drawing it, for a window nobody looks at.
class StillWhenHidden extends StatefulWidget {
  const StillWhenHidden({super.key, required this.child});

  final Widget child;

  @override
  State<StillWhenHidden> createState() => _StillWhenHiddenState();
}

class _StillWhenHiddenState extends State<StillWhenHidden> {
  late final AppLifecycleListener _lifecycle;

  @override
  void initState() {
    super.initState();
    _lifecycle = AppLifecycleListener(
      onStateChange: (_) {
        if (mounted) setState(() {});
      },
    );
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    // Inactive is still on screen: a window without the focus.
    final seen = switch (SchedulerBinding.instance.lifecycleState) {
      AppLifecycleState.hidden ||
      AppLifecycleState.paused ||
      AppLifecycleState.detached => false,
      _ => true,
    };
    return TickerMode(enabled: seen, child: widget.child);
  }
}
