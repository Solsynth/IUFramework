// Command bench_flutter is Flutter's app for the comparison of
// benchmarks/README.md, with the scenes the other frameworks' apps have.
//
// It uses widgets only (no Material): the views rebuild from the frame's
// state every frame, as Flutter apps do, and a Ticker drives each animated
// scene at the display's refresh, taking its step before the frame is built.
import 'dart:async';
import 'dart:io';
import 'dart:math' as math;

import 'package:flutter/scheduler.dart';
import 'package:flutter/widgets.dart';

const wordList = [
  'window', 'button', 'layout', 'render', 'scroll', 'update', 'shadow', 'cursor',
  'memory', 'thread', 'signal', 'bitmap', 'stroke', 'column', 'editor', 'kernel',
  'packet', 'vector', 'syntax', 'buffer', 'format', 'cipher', 'socket', 'module',
  'branch', 'commit', 'server', 'client', 'screen', 'pointer', 'display', 'palette',
];

/// The text of a seed, the same in every framework's app.
String words(int seed, int n) {
  var x = seed & 0xFFFFFFFF;
  final b = StringBuffer();
  for (var i = 0; i < n; i++) {
    x = (x * 1103515245 + 12345) & 0xFFFFFFFF;
    if (i > 0) b.write(' ');
    b.write(wordList[(x >> 16) % wordList.length]);
  }
  return b.toString();
}

double cellValue(int cell, int frame) => ((cell * 7919 + frame * 31) % 100000) / 100.0;

double documentWidth(int frame) => (600 + 150 * math.sin(frame / 30)).roundToDouble();

Color cellColor(double v) {
  if (v < 333) return const Color(0xFFF6C9C4);
  if (v < 666) return const Color(0xFFF4E8B8);
  return const Color(0xFFC6E9C8);
}

int env(String name, int fallback) {
  final v = Platform.environment[name];
  return v == null ? fallback : int.tryParse(v) ?? fallback;
}

/// Says a line on standard output and starts writing it out at once.
void say(String line) {
  stdout.writeln(line);
  unawaited(stdout.flush());
}

/// Times frames and says on standard output how the run goes.
class Recorder {
  Recorder()
      : warmup = env('BENCH_WARMUP', 120),
        frames = env('BENCH_FRAMES', 600);

  final int warmup;
  final int frames;
  int seen = 0;
  DateTime? started;
  DateTime? last;
  final List<Duration> intervals = [];

  /// Counts a frame, and reports whether the run wants another.
  bool tick() {
    final now = DateTime.now();
    seen++;
    if (seen == warmup) {
      say('start');
      started = now;
    } else if (seen > warmup && seen <= warmup + frames) {
      intervals.add(now.difference(last!));
      if (intervals.length == frames) {
        final us = (intervals..sort()).map((d) => d.inMicroseconds).toList();
        say(
          'done {"frames":$frames,"wallUs":${now.difference(started!).inMicroseconds},'
          '"p50Us":${us[frames ~/ 2]},"p99Us":${us[frames * 99 ~/ 100]},'
          '"maxUs":${us[frames - 1]}}',
        );
      }
    }
    last = now;
    return seen <= warmup + frames;
  }
}

const buttonStyle = TextStyle(fontSize: 13, color: Color(0xFF000000));
const itemText = TextStyle(fontSize: 13, color: Color(0xFF000000));
const itemSub = TextStyle(fontSize: 11, color: Color(0xFF707070));
const cellText = TextStyle(fontSize: 11, color: Color(0xFF101010));
const paragraph = TextStyle(fontSize: 13, color: Color(0xFF000000));

final paragraphs = [
  for (var i = 0; i < 40; i++) words(i + 1, 70),
];

/// counter: the smallest app, for starting and idling.
class CounterScene extends StatefulWidget {
  const CounterScene({super.key});

  @override
  State<CounterScene> createState() => _CounterSceneState();
}

class _CounterSceneState extends State<CounterScene> {
  int n = 0;

  Widget button(String label, {String? semantic, double? width, required VoidCallback onTap}) {
    return Semantics(
      label: semantic ?? label,
      button: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: Container(
          width: width,
          alignment: Alignment.center,
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
          decoration: BoxDecoration(
            color: const Color(0xFFE8E8E8),
            borderRadius: BorderRadius.circular(6),
          ),
          child: Text(label, style: buttonStyle),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return ColoredBox(
      color: const Color(0xFFFFFFFF),
      child: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.center,
          spacing: 16,
          children: [
            Text('$n', style: const TextStyle(fontSize: 56, fontWeight: FontWeight.bold, color: Color(0xFF000000))),
            Row(
              mainAxisSize: MainAxisSize.min,
              spacing: 8,
              children: [
                button('−', semantic: 'Decrement', width: 44, onTap: () => setState(() => n -= 1)),
                button('Reset', onTap: () => setState(() => n = 0)),
                button('+', semantic: 'Increment', width: 44, onTap: () => setState(() => n += 1)),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

/// BenchmarkApp is the root of each scene.
class BenchmarkApp extends StatefulWidget {
  const BenchmarkApp({super.key, required this.scene});

  final String scene;

  @override
  State<BenchmarkApp> createState() => _BenchmarkAppState();
}

class _BenchmarkAppState extends State<BenchmarkApp> with SingleTickerProviderStateMixin {
  Ticker? _ticker;
  Recorder? _recorder;
  final ScrollController _list = ScrollController();
  double _offset = 0;
  int _frame = 0;

  @override
  void initState() {
    super.initState();
    if (widget.scene != 'counter') {
      _recorder = Recorder();
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!mounted) return;
        _ticker = createTicker(_onTick)..start();
      });
    }
  }

  void _onTick(Duration elapsed) {
    final rec = _recorder!;
    if (!rec.tick()) {
      _ticker!.stop();
      return;
    }
    switch (widget.scene) {
      case 'list':
        _offset += 8;
        if (_list.hasClients) _list.jumpTo(_offset);
      case 'grid':
      case 'document':
        setState(() => _frame++);
    }
  }

  @override
  void dispose() {
    _ticker?.stop();
    _ticker?.dispose();
    _list.dispose();
    super.dispose();
  }

  Widget _listScene() {
    return ColoredBox(
      color: const Color(0xFFFFFFFF),
      child: ListView.builder(
        controller: _list,
        itemCount: 100000,
        itemExtent: 40,
        itemBuilder: (context, i) => Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.center,
            spacing: 12,
            children: [
              Expanded(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text('Item $i', style: itemText, maxLines: 1, softWrap: false, overflow: TextOverflow.clip),
                    Text(
                      words(i + 1, 6),
                      style: itemSub,
                      maxLines: 1,
                      softWrap: false,
                      overflow: TextOverflow.clip,
                    ),
                  ],
                ),
              ),
              Text(
                cellValue(i, 0).toStringAsFixed(2),
                style: itemText,
                maxLines: 1,
                softWrap: false,
                overflow: TextOverflow.clip,
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _cell(int i) {
    final v = cellValue(i, _frame);
    return Container(
      width: 40,
      height: 20,
      color: cellColor(v),
      alignment: Alignment.center,
      child: Text(v.toStringAsFixed(2), style: cellText),
    );
  }

  Widget _gridScene() {
    return ColoredBox(
      color: const Color(0xFFFFFFFF),
      child: Align(
        alignment: Alignment.topLeft,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            for (var r = 0; r < 30; r++)
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [for (var c = 0; c < 20; c++) _cell(r * 20 + c)],
              ),
          ],
        ),
      ),
    );
  }

  Widget _documentScene() {
    return ColoredBox(
      color: const Color(0xFFFFFFFF),
      child: SingleChildScrollView(
        child: Align(
          alignment: Alignment.topLeft,
          child: Container(
            width: documentWidth(_frame),
            padding: const EdgeInsets.all(12),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 8,
              children: [for (final p in paragraphs) Text(p, style: paragraph)],
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return switch (widget.scene) {
      'counter' => const CounterScene(),
      'list' => _listScene(),
      'grid' => _gridScene(),
      'document' => _documentScene(),
      _ => const SizedBox.shrink(),
    };
  }
}

void main(List<String> args) {
  final scene = args.isEmpty ? 'counter' : args.first;
  const scenes = {'counter', 'list', 'grid', 'document'};
  if (!scenes.contains(scene)) {
    stderr.writeln('no scene "$scene"');
    exit(2);
  }
  final binding = WidgetsFlutterBinding.ensureInitialized();
  binding.waitUntilFirstFrameRasterized.then((_) => say('ready'));
  runApp(
    WidgetsApp(
      title: 'Benchmark',
      color: const Color(0xFFFFFFFF),
      textStyle: const TextStyle(fontSize: 13, color: Color(0xFF000000)),
      builder: (context, child) => BenchmarkApp(scene: scene),
    ),
  );
}
