import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:bench_flutter/main.dart';

Widget app(String scene) => WidgetsApp(
  color: const Color(0xFFFFFFFF),
  builder: (context, child) => BenchmarkApp(scene: scene),
);

void main() {
  test('words, cellValue and documentWidth match the other apps', () {
    expect(words(1, 3), 'shadow display button');
    expect(words(1, 6), 'shadow display button bitmap bitmap client');
    expect(cellValue(0, 0), 0);
    expect(cellValue(1, 0), 79.19);
    expect(cellValue(0, 1), 0.31);
    expect(documentWidth(0), 600);
  });

  testWidgets('counter counts', (tester) async {
    await tester.pumpWidget(app('counter'));
    expect(find.text('0'), findsOneWidget);
    await tester.tap(find.text('+'));
    await tester.pump();
    expect(find.text('1'), findsOneWidget);
    await tester.tap(find.text('−'));
    await tester.pump();
    expect(find.text('0'), findsOneWidget);
  });

  testWidgets('grid and document build', (tester) async {
    await tester.pumpWidget(app('grid'));
    expect(find.text('0.00'), findsWidgets);
    await tester.pumpWidget(const SizedBox.shrink());
    await tester.pumpWidget(app('document'));
    expect(find.text(words(1, 70)), findsOneWidget);
    await tester.pumpWidget(const SizedBox.shrink());
  });
}
