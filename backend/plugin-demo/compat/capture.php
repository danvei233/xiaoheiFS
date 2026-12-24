<?php
// Run with PHP 8.2+ and a trusted, pinned TuraIDC checkout. Default capture
// stays in memory. Each optional comparison only uses a loopback simulator.
declare(strict_types=1);

namespace {
    // The cancellation fixture returns an empty success message.
    if (!function_exists("mb_strtolower")) {
        function mb_strtolower(string $s):string {
            if ($s!=="") throw new RuntimeException("mbstring required for nonempty messages");
            return "";
        }
    }
    function config($key,$default=null) { return $default; }
    function throw_if($condition,$exception) { if ($condition) throw $exception; }
    final class Trace {
        public static array $calls = [];
        public static string $mode;
        public static int $port = 0;
        public static function record(string $method, string $url, string $body, array $headers): array {
            $path = parse_url($url, PHP_URL_PATH);
            $query = parse_url($url, PHP_URL_QUERY) ?: '';
            $json = isset($headers['Dcims-X-Sign']);
            $args = $json ? json_decode($body ?: '{}', false, 512, JSON_THROW_ON_ERROR) : null;
            if (!$json) {
                $values = [];
                foreach ($body === '' ? [] : explode('&',$body) as $pair) {
                    [$key,$value]=explode('=',$pair,2);
                    $values[urldecode($key)]=urldecode($value);
                }
                $args = (object)$values;
            }
            $auth = $headers['access-token'] ?? '';
            foreach ($headers as $header) {
                if (str_starts_with(strtolower((string)$header), 'authorization: ')) {
                    $auth = trim(substr($header, 15));
                }
            }
            if (self::$port) {
                $http = [
                    'method'=>$method, 'timeout'=>3, 'follow_location'=>0,
                    'header'=>"Content-Type: application/x-www-form-urlencoded\r\n".
                        ($auth === '' ? '' : "Authorization: $auth\r\n"),
                ];
                if (!empty(self::$mode) && in_array(self::$mode,['dcims','legacy'],true)) {
                    $http['header']='Content-Type: '.($json?'application/json':'application/x-www-form-urlencoded')."\r\n";
                    foreach ($headers as $key=>$value) {
                        if ($key==='access-token' || str_starts_with($key,'Dcims-X-')) {
                            $http['header'].="$key: $value\r\n";
                        }
                    }
                }
                if ($method !== 'GET') $http['content']=$body;
                $target='http://127.0.0.1:'.self::$port.$path.($query === '' ? '' : '?'.$query);
                $response=file_get_contents($target,false,stream_context_create(['http'=>$http]));
                if ($response===false) throw new RuntimeException('fixture request failed');
                return json_decode($response,true,512,JSON_THROW_ON_ERROR);
            }
            self::$calls[self::$mode][] = [
                'method'=>$method, 'path'=>$path, 'query'=>$query,
                'body'=>$args, 'auth'=>$auth, 'signature'=>$headers['Dcims-X-Sign'] ?? '',
            ];
            $reply=self::reply($method,$path);
            $index=array_key_last(self::$calls[self::$mode]);
            self::$calls[self::$mode][$index]['reply']=$reply;
            return $reply;
        }

        private static function reply(string $method,string $path): array {
            $link = 'https://console.example.invalid/vnc';
            $data = ['id'=>42, 'primary_ip'=>'192.0.2.42', 'power_status'=>'on','task_name'=>'idle', 'vnc_link_url'=>$link, 'vnc_url'=>$link];
            if (str_contains($path,'/99/')) return ['status'=>400,'msg'=>'rejected'];
            if ($path==='/v1/areas') return ['data'=>[['id'=>8,'name'=>'test']]];
            if ($path==='/v1/image') return ['data'=>[
                ['id'=>13,'status'=>0,'name'=>'Retired'],['id'=>14,'status'=>1,'name'=>'Debian']
            ]];
            if ($path==='/api/v1/mirror_os/enable') return ['status'=>200,'data'=>['os'=>[['mirror_os_id'=>14,'os_name'=>'Debian']]]];
            if ($path === '/v1/login' || $path === '/index.php') return ['token'=>'fixture'];
            if ($path === '/zjmf_api_login') return ['status'=>200,'jwt'=>'fixture'];
            if (self::$mode === 'legacy') {
                if ($method==='GET') return ['status'=>'on','id'=>42,'mainip'=>'192.0.2.42'];
                return ['status'=>'success','vnc_url_https'=>$link,'data'=>['id'=>42]];
            }
            if ($path==='/host/header') $data = ['host_data'=>['id'=>42,'cpu'=>2,'domainstatus'=>'Active','dedicatedip'=>'192.0.2.42','nextduedate'=>1893456000]];
            if (str_ends_with($path,'/upgradeconfig/checkout')) return ['status'=>1001,'data'=>['invoiceid'=>98]];
            if ($path==='/cart/clear') return ['status'=>200];
            if ($path==='/cart/add_to_shop') return ['status'=>200,'data'=>['position'=>3]];
            if ($path==='/cart/settle') return ['status'=>200,'data'=>['invoiceid'=>99]];
            if ($path==='/apply_credit') return ['status'=>1001,'data'=>['invoiceid'=>99,'hostid'=>[42]]];
            if ($path==='/api/product/prodetail') $data=['detail'=>[81=>['id'=>81,'name'=>'Basic','config_groups'=>[['options'=>[['id'=>21,'option_type'=>5,'sub'=>[['id'=>14,'option_name'=>'Debian']]]]]],'product_pricings'=>[['currency'=>3,'monthly'=>'10.50']]]]];
            if ($path==='/host/renew') return ['status'=>1001,'data'=>['invoiceid'=>43]];
            return ['status'=>200,'data'=>$data];
        }
    }
}
namespace Illuminate\Http\Client {
    final class Response {
        public function __construct(private array $payload) {}
        public function body(): string { return json_encode($this->payload, JSON_THROW_ON_ERROR); }
        public function status(): int { return 200; }
    }
    final class PendingRequest {
        private array $headers=[];
        private string $body='';
        public function timeout(int $timeout): self { return $this; }
        public function asForm(): self { return $this; }
        public function withBody(string $s,string $type): self { $this->body=$s;return $this; }
        public function withHeaders(array $headers): self { $this->headers=$headers;return $this; }
        public function get(string $url): Response { return $this->send('GET',$url); }
        public function post(string $url,array $data): Response {
            $this->body=http_build_query($data);
            return $this->send('POST',$url);
        }
        public function send(string $method,string $url): Response {
            return new Response(\Trace::record($method,$url,$this->body,$this->headers));
        }
    }
}
namespace Illuminate\Support\Facades {
    final class Log {
        public static function info(...$args) {}
        public static function warning(...$args) {}
    }
    final class Http {
        public static function acceptJson() { return new \Illuminate\Http\Client\PendingRequest(); }
    }
    final class Cache {
        private static array $values=[];
        public static function store($name) { return new \Illuminate\Contracts\Cache\Repository(); }
        public static function get($k) { return self::$values[$k]??null; }
        public static function put($k,$v,$ttl) { self::$values[$k]=$v; }
    }
}
namespace Illuminate\Contracts\Cache {
    class Repository { public function get($k,$default) { return 'fixture'; } }
}
namespace App\Services\Integrations\Plugins {
    final class PluginBindingResolver {
        public function upstreamProductIdForProduct($product) { return 81; }
    }
}
namespace App\Services\Upstream {
    class ProviderKey { const ZJMF_FINANCE_API='zjmf'; }
}
namespace App\Support {
    final class ProductConfigOptionPresenter {
        public static function present($items) { return $items; }
    }
}
namespace App\Exceptions {
    class BusinessException extends \RuntimeException {}
}
namespace App\Models {
    class Product {
        public int $id=81;
        public array $config_options=[['id'=>21,'option_type'=>5,'field'=>'os','sub'=>[['id'=>14,'option_name'=>'Debian']]]];
        public function getAttribute($name) { return null; }
    }
    class Order {
        public int $id=12;
        public string $order_no='test12', $billing_cycle='monthly';
        public function __construct(public Product $product, public array $config_snapshot) {}
    }
    class Supplier {
        public int $id=1;
        public array $provider_config=[];
        public string $api_username='agent';
        public string $api_key='sample+&~';
    }
}
namespace App\Services\Upstream\Drivers\HostingPanelApi {
    final class HostingPanelApiTransport {
        public function requestText(...$args): string {
            return json_encode($this->request(...$args), JSON_THROW_ON_ERROR);
        }
        public function requestWithMeta(...$args) {
            return ['response'=>$this->request(...$args),'http_code'=>200,'headers'=>[],'content_type'=>'application/json'];
        }
        public function request($supplier,$method,$path,$payload=[],$jwt=null,$headers=[],$query=[]) {
            return \Trace::record($method,$path.'?'.http_build_query($query),http_build_query($payload),$headers);
        }
    }
}
namespace TuraIDC\Plugins\Servers\MofangCloud\Lib {
    // Freeze only this namespace in the offline PHP process.
    function random_bytes(int $length): string { return str_repeat(chr(17),$length); }
    function time(): int { return 1735689600; }
}
namespace {
    use TuraIDC\Plugins\Servers\MofangCloud\Lib as Cloud;
    use TuraIDC\Plugins\Servers\ZjmfFinance\Lib as Finance;
    use App\Services\Upstream\Drivers\HostingPanelApi\HostingPanelApiTransport;
    $cloud=$argc===5 && $argv[2]==='--local-cloud' && in_array($argv[4],['dcims','legacy'],true);
    if ($cloud || ($argc===4 && $argv[2]==='--local-358')) {
        $port=filter_var($argv[3], FILTER_VALIDATE_INT);
        if (!$port || $port<1 || $port>65535) throw new RuntimeException('invalid local port');
        Trace::$port=$port;
    }
    if (($argc!==2 && !Trace::$port) || !is_dir($argv[1].'/backend/plugins/servers')) {
        throw new RuntimeException('usage: php capture.php <trusted TuraIDC checkout>');
    }
    $root = $argv[1].'/backend/plugins/servers/';
    spl_autoload_register(static function($name) use ($root) {
        foreach (['MofangCloud'=>'mofang_cloud','ZjmfFinance'=>'zjmf_finance'] as $ns=>$dir) {
            $prefix='TuraIDC\\Plugins\\Servers\\'.$ns.'\\Lib\\';
            if (str_starts_with($name,$prefix)) require_once $root.$dir.'/lib/'.substr($name,strlen($prefix)).'.php';
        }
    });
    $password='Test+/&~汉字';
    if (Trace::$port && !$cloud) {
        require_once $argv[1].'/backend/app/Constants/BillingCycle.php';
        $supplier=new App\Models\Supplier();
        $driver=new HostingPanelApiTransport();
        $auth=new Finance\ZjmfAuthManager($driver);
        $transport=new Finance\ZjmfFinanceTransport($driver,$auth);
        $jwt=$auth->loginResponse($supplier)['jwt'];
        $order=new App\Models\Order(new App\Models\Product(),['os'=>14,'hostname'=>'fixture','password'=>$password]);
        $purchase=new Finance\ZjmfProvisionService($transport,new App\Services\Integrations\Plugins\PluginBindingResolver());
        $out=$purchase->provisionOrder($order,$supplier);
        $id=$out['upstream_host_id'];
        $ops=new Finance\ZjmfConsoleService($transport);
        $inspect=static function () use ($ops,$supplier,$id,$jwt) {
            $host=$ops->getHostDetail($supplier,$id,$jwt)['data']['host'];
            $power=$ops->getModuleStatus($supplier,$id,'host',$jwt)['data']['status'];
            return [(int)$host['nextduedate'],$power];
        };
        [$before,$initial]=$inspect();
        $ops->powerAction($supplier,$id,'off',$jwt);
        [, $stopped]=$inspect();
        $ops->powerAction($supplier,$id,'on',$jwt);
        $ops->powerAction($supplier,$id,'reboot',$jwt);
        $ops->resetPassword($supplier,$id,$password,$jwt);
        $ops->reinstall($supplier,$id,'14',$jwt);
        $link=$ops->getVncUrl($supplier,$id,$jwt)['data']['url'];
        [, $running]=$inspect();
        $renew=(new Finance\ZjmfRenewService($transport))->renewServiceInvoice($supplier,$id,'monthly');
        [$after]=$inspect();
        $cancel=(new Finance\ZjmfNetworkService($transport,$ops))->terminateHost($supplier,$id,'test',$jwt);
        echo json_encode([
            'id'=>$id,'invoice'=>$out['upstream_invoice_id'],'initial'=>$initial,'stopped'=>$stopped,
            'running'=>$running,'link'=>$link,'before'=>$before,'after'=>$after,
            'paid'=>$renew['payment_completed'],'check'=>$renew['fund_status'],'cancel'=>$cancel['status'],
        ],JSON_THROW_ON_ERROR);
        exit;
    }
    foreach ([Cloud\CloudApiMode::Dcims,Cloud\CloudApiMode::Legacy] as $mode) {
        if ($cloud && $mode->value!==$argv[4]) continue;
        Trace::$mode=$mode->value;
        $creds=new Cloud\CloudCredentials(1,'https://example.invalid','agent','sample+&~',$mode);
        $ops=$mode===Cloud\CloudApiMode::Dcims
            ? new Cloud\DcimsCloudOperations(new Cloud\DcimsCloudClient($creds))
            : new Cloud\LegacyCloudOperations(new Cloud\LegacyCloudClient($creds));
        if ($mode===Cloud\CloudApiMode::Legacy && $ops->areas()[0]['id']!==8) {
            throw new RuntimeException('area mismatch');
        }
        $images=$ops->reinstallOptions(42);
        if (array_column($images,'id')!==[14]) throw new RuntimeException('image mismatch');
        $instance=$ops->provision(['config_options'=>['client'=>31,'port'=>22], 'ip_num'=>1,
            'area_id'=>8,'os_id'=>14,'hostname'=>'fixture','cpu'=>2,'memory'=>2048,'disk'=>40,
            'bandwidth'=>10,'port'=>22,'password'=>$password]);
        if ($instance['host_id']!==42) throw new RuntimeException('provision mismatch');
        foreach (['on','off','reboot'] as $action) $ops->power($action,42);
        $ops->resetPassword(42,$password);
        $ops->reinstall(42,['os_id'=>14,'password'=>$password,'port'=>22]);
        $ops->vnc(42);
        $ops->suspend(42);
        $ops->unsuspend(42);
        $ops->hostDetail(42);
        $ops->hostStatus(42);
        $ops->changeConfig(42,['in_bw'=>20,'out_bw'=>20]);
        if ($cloud && $mode===Cloud\CloudApiMode::Legacy) {
            $ops->hostDetail(42);
            $ops->hostStatus(42);
            $ops->changeConfig(42,['cpu'=>3,'memory'=>4096]);
        }
        $ops->terminate(42);
        try {
            $ops->power('off',99);
            throw new RuntimeException('rejected shutdown considered successful');
        } catch (Cloud\CloudApiException $e) {
            // An explicit business rejection must not result in a retry.
        }
    }
    if ($cloud) exit;
    Trace::$mode='zjmf';
    $driver = new HostingPanelApiTransport();
    $auth = new Finance\ZjmfAuthManager($driver);
    $transport = new Finance\ZjmfFinanceTransport($driver,$auth);
    $ops = new Finance\ZjmfConsoleService($transport);
    $supplier = new App\Models\Supplier();
    $jwt = $auth->loginResponse($supplier)['jwt'];
    $ops->getHostDetail($supplier,42,$jwt);
    $ops->getModuleStatus($supplier,42,'host',$jwt);
    foreach (['on','off','reboot'] as $action) $ops->powerAction($supplier,42,$action,$jwt);
    $ops->resetPassword($supplier,42,$password,$jwt);
    $ops->reinstall($supplier,42,'14',$jwt);
    $ops->getVncUrl($supplier,42,$jwt);
    $cfg = new Finance\ZjmfProductConfigGateway($transport);
    $product = $cfg->fetch($supplier,81,$jwt);
    if ($product['data']['products']['id'] !== 81) throw new RuntimeException('catalog mismatch');
    require_once $argv[1].'/backend/app/Constants/BillingCycle.php';
    $ops->getHostDetail($supplier,42,$jwt);
    $ops->getModuleStatus($supplier,42,'host',$jwt);
    $renew = new Finance\ZjmfRenewService($transport);
    (new ReflectionMethod($renew,'submitRenewal'))->invoke($renew,$supplier,42,'monthly',$jwt);
    Trace::$mode='checkout';
    $order=new App\Models\Order(new App\Models\Product(),['os'=>14,'hostname'=>'fixture','password'=>$password]);
    $purchase=new Finance\ZjmfProvisionService($transport,new App\Services\Integrations\Plugins\PluginBindingResolver());
    $out=$purchase->provisionOrder($order,$supplier);
    if ($out['upstream_host_id']!==42 || $out['upstream_invoice_id']!==99) throw new RuntimeException('checkout mismatch');
    Trace::$mode='module_v1';
    $network=new Finance\ZjmfNetworkService($transport,$ops);
    $ops->getHostDetail($supplier,42,$jwt);
    $ops->getModuleStatus($supplier,42,'host',$jwt);
    $network->previewHostConfigUpgrade($supplier,42,[101=>4],$jwt);
    $network->checkoutHostConfigUpgrade($supplier,42,$jwt);
    $network->terminateHost($supplier,42,'test',$jwt);
    $groups=[];
    foreach (Trace::$calls as $name=>$cases) {
        $rows = array_map(static fn ($c) => json_encode($c,JSON_THROW_ON_ERROR|JSON_UNESCAPED_UNICODE|JSON_UNESCAPED_SLASHES),$cases);
        $groups[]='  "'.$name.'": ['."\n    ".implode(",\n    ",$rows)."\n  ]";
    }
    echo "{\n".implode(",\n",$groups)."\n}\n";
}
