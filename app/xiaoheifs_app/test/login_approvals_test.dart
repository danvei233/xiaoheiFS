import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:provider/provider.dart';
import 'package:opensource_adminapp/app_state.dart';
import 'package:opensource_adminapp/models/session.dart';
import 'package:opensource_adminapp/services/api_client.dart';
import 'package:opensource_adminapp/screens/login_approvals.dart';

class FakeClient extends ApiClient {
  FakeClient() : super(baseUrl: 'https://test.invalid');
  final pending = <Completer<Map<String, dynamic>>>[];
  final decisions = <Object?>[];
  @override
  Future<Map<String, dynamic>> postJson(
    String path, {
    http.Client? transport,
    Object? body,
    Map<String, String>? query,
  }) {
    if (path.endsWith('/pending')) {
      final c = Completer<Map<String, dynamic>>();
      pending.add(c);
      return c.future;
    }
    if (!path.endsWith('/decision')) throw StateError(path);
    decisions.add(body);
    return Future.value({'ok': true});
  }
}

class FakeState extends AppState {
  final client = FakeClient();
  @override
  Session get session => const Session(
    username: 'alice',
    apiUrl: 'https://test.invalid',
    authType: 'password',
  );
  @override
  ApiClient get apiClient => client;
}

void main() {
  test('QR accepts only an opaque local administrator request', () {
    const id = '12345678901234567890123456789012';
    expect(approvalId('xiaoheifs://admin-login/$id'), id);
    for (final v in [
      null,
      'https://other.site/$id',
      'xiaoheifs://admin-login/$id?server=evil',
      'xiaoheifs://admin-login/short',
    ]) {
      expect(approvalId(v), isNull);
    }
  });
  testWidgets('network failures back off and listener resumes', (tester) async {
    final state = FakeState();
    await tester.pumpWidget(
      ChangeNotifierProvider<AppState>.value(
        value: state,
        child: const MaterialApp(home: LoginApprovals(child: Scaffold())),
      ),
    );
    await tester.pump(const Duration(milliseconds: 10));
    state.client.pending.single.completeError(TimeoutException('offline'));
    await tester.pump(const Duration(seconds: 1));
    expect(state.client.pending, hasLength(1));
    await tester.pump(const Duration(seconds: 2));
    expect(state.client.pending, hasLength(2));
    state.client.pending.last.complete({'status': 'idle'});
    await tester.pump();
    await tester.pumpWidget(const SizedBox.shrink());
  });
  for (final approve in [true, false]) {
    testWidgets('only foreground, no implicit approval, decision $approve', (
      tester,
    ) async {
      final state = FakeState();
      final client = state.client;
      await tester.pumpWidget(
        ChangeNotifierProvider<AppState>.value(
          value: state,
          child: const MaterialApp(home: LoginApprovals(child: Scaffold())),
        ),
      );
      await tester.pump(const Duration(milliseconds: 10));
      expect(client.pending, hasLength(1));
      final request = {
        'number': '1234',
        'id': 'test',
        'expires_at': DateTime.now().millisecondsSinceEpoch ~/ 1000 + 120,
        'ip': '127.0.0.1',
        'browser': 'Edge',
      };
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.paused);
      client.pending.first.complete(request);
      await tester.pump(const Duration(seconds: 3));
      expect(find.text('1234'), findsNothing);
      expect(client.pending, hasLength(1));
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
      await tester.pump(const Duration(milliseconds: 10));
      expect(client.pending, hasLength(2));
      client.pending.last.complete(request);
      await tester.pump();
      await tester.pumpAndSettle();
      expect(find.text('1234'), findsOneWidget);
      expect(client.decisions, isEmpty);
      await tester.pump(const Duration(milliseconds: 400));
      await tester.tap(find.text(approve ? '同意登录' : '拒绝'));
      await tester.pumpAndSettle();
      expect(client.decisions, [
        {'id': 'test', 'decision': approve ? 'approve' : 'deny'},
      ]);
      await tester.pumpWidget(const SizedBox.shrink());
    });
  }
}
