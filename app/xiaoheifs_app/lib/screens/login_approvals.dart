import 'dart:async';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:http/http.dart' as http;
import 'package:mobile_scanner/mobile_scanner.dart';
import 'package:provider/provider.dart';

import '../app_state.dart';
import '../services/api_client.dart';

const _endpoint = '/admin/api/v1/auth/approval';

// Never follow an address from a QR. Resolve the opaque ID only against the
// server selected at login, using the current administrator's App session.
String? approvalId(String? value) => RegExp(
  r'^xiaoheifs://admin-login/([a-f0-9]{32})$',
).firstMatch(value ?? '')?.group(1);

class ApprovalAction extends Notification {
  const ApprovalAction({required this.scan});
  final bool scan;
}

class LoginApprovals extends StatefulWidget {
  const LoginApprovals({super.key, required this.child});
  final Widget child;
  @override
  State<LoginApprovals> createState() => _LoginApprovalsState();
}

class _LoginApprovalsState extends State<LoginApprovals>
    with WidgetsBindingObserver {
  bool _foreground = true;
  bool _busy = false;
  int _generation = 0;
  int _failures = 0;
  bool _warned = false;
  Timer? _next;
  http.Client? _connection;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    final state = WidgetsBinding.instance.lifecycleState;
    _foreground = state == null || state == AppLifecycleState.resumed;
    WidgetsBinding.instance.addPostFrameCallback((_) => _schedule());
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    _foreground = state == AppLifecycleState.resumed;
    _stopListening();
    if (_foreground) _schedule();
  }

  void _stopListening() {
    _generation++;
    _next?.cancel();
    _connection?.close();
    _connection = null;
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _stopListening();
    super.dispose();
  }

  void _schedule([int seconds = 0]) {
    if (!mounted || !_foreground || _busy) return;
    _next?.cancel();
    _next = Timer(Duration(seconds: seconds), () => _check());
  }

  void _message(String value) {
    if (!mounted || !_foreground) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(value)));
  }

  Future<void> _check({ApprovalAction? manual}) async {
    if (!mounted || !_foreground || _busy) return;
    final state = context.read<AppState>();
    final session = state.session;
    final client = state.apiClient;
    if (session == null || client == null || session.authType != 'password') {
      if (manual != null) _message('请使用管理员账号和密码登录 App 后确认');
      return;
    }
    _stopListening();
    final serial = _generation;
    var ownsDialog = manual != null;
    _busy = ownsDialog;
    var delay = 1;
    bool sameAccount() =>
        mounted &&
        _foreground &&
        state.session?.apiUrl == session.apiUrl &&
        state.session?.username == session.username;
    try {
      final Map<String, dynamic> request;
      if (manual?.scan == true) {
        if (!Platform.isAndroid && !Platform.isIOS) {
          _message('请使用手机管理员 App 扫码');
          return;
        }
        final id = await Navigator.of(
          context,
        ).push<String>(MaterialPageRoute(builder: (_) => const _Scanner()));
        if (id == null || !sameAccount()) return;
        request = await client
            .postJson('$_endpoint/scan', body: {'id': id})
            .timeout(const Duration(seconds: 10));
      } else {
        final transport = http.Client();
        _connection = transport;
        try {
          request = await client
              .postJson(
                '$_endpoint/pending',
                transport: transport,
                body: {'wait': manual == null},
              )
              .timeout(const Duration(seconds: 25));
        } finally {
          transport.close();
          if (identical(_connection, transport)) _connection = null;
        }
      }
      if (!sameAccount() || (manual == null && serial != _generation)) return;
      _failures = 0;
      _warned = false;
      if (request['id'] == null) {
        if (manual != null) _message('暂无待确认的登录请求');
        return;
      }
      ownsDialog = true;
      _busy = true;
      if (!mounted) return;
      final decision = await showDialog<String>(
        context: context,
        barrierDismissible: false,
        builder: (_) => LoginDecision(
          request: request,
          site: Uri.parse(session.apiUrl).authority,
          username: session.username,
        ),
      );
      if (!sameAccount() || decision == null) return;
      await state.apiClient!
          .postJson(
            '$_endpoint/decision',
            body: {'id': request['id'], 'decision': decision},
          )
          .timeout(const Duration(seconds: 10));
      _message(decision == 'approve' ? '已同意，请返回浏览器' : '已拒绝登录');
    } catch (e) {
      if (!ownsDialog && serial != _generation) return;
      if (!_busy && !_warned && e is ApiException && e.status == 403) {
        _warned = true;
        _message('如需确认网页登录，请在管理员 App 中重新登录一次');
      }
      if (_busy) {
        _message(
          e is ApiException && e.status == 403
              ? '请求已失效或会话未授权，请检查站点并重新登录管理员 App'
              : '无法确认登录，请检查网络和浏览器中的请求状态',
        );
      }
      _failures = (_failures + 1).clamp(1, 5);
      delay = 1 << _failures;
    } finally {
      if (serial == _generation || ownsDialog) {
        _busy = false;
        _schedule(delay);
      }
    }
  }

  @override
  Widget build(BuildContext context) => NotificationListener<ApprovalAction>(
    onNotification: (action) {
      _check(manual: action);
      return true;
    },
    child: widget.child,
  );
}

class LoginDecision extends StatefulWidget {
  const LoginDecision({
    super.key,
    required this.request,
    required this.site,
    required this.username,
  });
  final Map<String, dynamic> request;
  final String site, username;
  @override
  State<LoginDecision> createState() => _LoginDecisionState();
}

class _LoginDecisionState extends State<LoginDecision> {
  late final Timer _timer;
  int get _seconds =>
      (widget.request['expires_at'] as int) -
      DateTime.now().millisecondsSinceEpoch ~/ 1000;
  @override
  void initState() {
    super.initState();
    _timer = Timer.periodic(const Duration(seconds: 1), (_) {
      if (_seconds <= 0 && ModalRoute.of(context)?.isCurrent == true) {
        _timer.cancel();
        Navigator.pop(context);
      } else {
        setState(() {});
      }
    });
  }

  @override
  void dispose() {
    _timer.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final r = widget.request;
    return AlertDialog(
      title: const Text('确认管理后台登录'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('${widget.username} · ${widget.site}'),
            const SizedBox(height: 10),
            Text('${r["browser"]} · ${r["ip"]}'),
            const SizedBox(height: 16),
            const Text('请核对网页上的数字'),
            Center(
              child: Text(
                r['number'].toString(),
                style: const TextStyle(
                  fontSize: 38,
                  fontWeight: FontWeight.bold,
                  letterSpacing: 6,
                  color: Color(0xff0052d9),
                ),
              ),
            ),
            const Text('如果不是你本人发起，或数字不一致，请拒绝。'),
            Text(_seconds > 0 ? '剩余 $_seconds 秒' : '已过期'),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context, 'deny'),
          child: const Text('拒绝'),
        ),
        FilledButton(
          onPressed: _seconds <= 0
              ? null
              : () {
                  if (_seconds > 0) Navigator.pop(context, 'approve');
                },
          child: const Text('同意登录'),
        ),
      ],
    );
  }
}

class _Scanner extends StatefulWidget {
  const _Scanner();
  @override
  State<_Scanner> createState() => _ScannerState();
}

class _ScannerState extends State<_Scanner> {
  bool done = false;
  String hint = '请扫描本人打开的管理后台登录二维码';
  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('扫一扫')),
    body: Column(
      children: [
        Expanded(
          child: MobileScanner(
            errorBuilder: (_, _) =>
                const Center(child: Text('无法使用摄像头，请检查相机权限')),
            onDetect: (capture) {
              if (done || !mounted) return;
              for (final code in capture.barcodes) {
                final id = approvalId(code.rawValue);
                if (id == null) continue;
                done = true;
                Navigator.pop(context, id);
                return;
              }
              setState(() => hint = '未识别登录码，请在管理后台选择扫码登录');
            },
          ),
        ),
        SafeArea(
          child: Padding(padding: const EdgeInsets.all(20), child: Text(hint)),
        ),
      ],
    ),
  );
}
