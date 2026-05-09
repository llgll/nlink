<script setup>
import { ref, onMounted, computed } from 'vue';
import { db } from './db';
import { liveQuery } from 'dexie';

// Auth State
const isLoggedIn = ref(localStorage.getItem('isLoggedIn') === 'true');
const authMode = ref('login');
const authForm = ref({ email: '', password: '' });
const authError = ref('');
const currentUser = ref({ email: 'admin@nlink', id: '882934102' });

onMounted(async () => {
  const savedUser = localStorage.getItem('currentUser');
  if (savedUser) {
    currentUser.value = JSON.parse(savedUser);
  }
});

const handleAuth = async () => {
  authError.value = '';
  if (!authForm.value.email || !authForm.value.password) {
    authError.value = '请填写邮箱和密码';
    return;
  }

  if (authMode.value === 'register') {
    try {
      const existing = await db.users.where('email').equals(authForm.value.email).first();
      if (existing) {
        authError.value = '该邮箱已注册';
        return;
      }
      await db.users.add({
        email: authForm.value.email,
        password: authForm.value.password
      });
      authMode.value = 'login';
      authError.value = '注册成功，请登录';
    } catch (e) {
      authError.value = '注册失败';
    }
  } else {
    if (authForm.value.email === 'admin@nlink' && authForm.value.password === 'admin') {
      const adminUser = { email: 'admin@nlink', id: '882934102' };
      isLoggedIn.value = true;
      localStorage.setItem('isLoggedIn', 'true');
      localStorage.setItem('currentUser', JSON.stringify(adminUser));
      currentUser.value = adminUser;
      return;
    }

    const user = await db.users.where('email').equals(authForm.value.email).first();
    if (user && user.password === authForm.value.password) {
      isLoggedIn.value = true;
      localStorage.setItem('isLoggedIn', 'true');
      localStorage.setItem('currentUser', JSON.stringify(user));
      currentUser.value = user;
    } else {
      authError.value = '邮箱或密码错误';
    }
  }
};

const handleLogout = () => {
  isLoggedIn.value = false;
  localStorage.removeItem('isLoggedIn');
  localStorage.removeItem('currentUser');
  currentUser.value = { email: '', id: '' };
};

// Navigation State
const currentTab = ref('devices');
const tabs = [
  { id: 'devices', name: '设备', icon: 'router' },
  { id: 'mesh', name: '组网', icon: 'hub' },
  { id: 'forwarding', name: '转发', icon: 'sync_alt' },
  { id: 'profile', name: '我的', icon: 'person' }
];

// Data State
const devices = ref([]);
const rules = ref([]);

// Fetch data using liveQuery (Dexie observability)
liveQuery(() => db.devices.toArray()).subscribe(val => devices.value = val);
liveQuery(() => db.rules.toArray()).subscribe(val => rules.value = val);

const onlineCount = computed(() => devices.value.filter(d => d.status === 'ONLINE').length);

// Modal States
const showAddDevice = ref(false);
const showAddRule = ref(false);

const newDevice = ref({
  name: '',
  type: 'desktop_windows',
  innerIp: '',
  outerIp: '---',
  os: 'Windows',
  version: 'v1.0.0',
  ipv6: '---',
  status: 'ONLINE'
});

const newRule = ref({
  name: '',
  protocol: 'TCP',
  localPort: '',
  targetIp: '',
  targetPort: '',
  status: 'active'
});

const addDevice = async () => {
  if (!newDevice.value.name) return;
  await db.devices.add({ ...newDevice.value });
  showAddDevice.value = false;
  newDevice.value = { name: '', type: 'desktop_windows', innerIp: '', outerIp: '---', os: 'Windows', version: 'v1.0.0', ipv6: '---', status: 'ONLINE' };
};

const addRule = async () => {
  if (!newRule.value.name || !newRule.value.localPort) return;
  await db.rules.add({ ...newRule.value });
  showAddRule.value = false;
  newRule.value = { name: '', protocol: 'TCP', localPort: '', targetIp: '', targetPort: '', status: 'active' };
};

const deleteDevice = async (id) => {
  if (confirm('确定要删除该设备吗？')) {
    await db.devices.delete(id);
  }
};

const deleteRule = async (id) => {
  if (confirm('确定要删除该规则吗？')) {
    await db.rules.delete(id);
  }
};
</script>

<template>
  <div class="min-h-screen flex flex-col max-w-md mx-auto relative shadow-2xl bg-background overflow-hidden">
    
    <!-- Top Nav Bar -->
    <header class="bg-surface border-b border-outline-variant h-12 flex items-center justify-between px-4 sticky top-0 z-50">
      <div class="flex items-center gap-2">
        <span class="material-symbols-outlined text-primary !text-[20px]">lan</span>
        <h1 class="text-[17px] font-black text-on-surface tracking-tight">NLink 管理端</h1>
      </div>
      <div class="flex items-center gap-3">
        <span class="text-[10px] font-black text-outline uppercase tracking-widest">v2.4.0</span>
        <button v-if="isLoggedIn" @click="handleLogout" class="material-symbols-outlined text-primary !text-[20px]">logout</button>
      </div>
    </header>

    <!-- Auth View -->
    <main v-if="!isLoggedIn" class="flex-1 flex flex-col items-center p-6 bg-background overflow-y-auto">
      
      <!-- Logo/Header Section -->
      <div class="mb-8 text-center pt-8 w-full">
        <div class="inline-flex items-center justify-center w-16 h-16 bg-primary shadow-lg shadow-primary/20 rounded-2xl mb-4">
          <span class="material-symbols-outlined text-white text-4xl">{{ authMode === 'login' ? 'hub' : 'person_add' }}</span>
        </div>
        <h2 class="text-xl font-black text-on-surface mb-1 tracking-tight">{{ authMode === 'login' ? '欢迎登录' : '注册新账号' }}</h2>
        <p class="text-xs text-outline font-medium">{{ authMode === 'login' ? '企业级高效组网管理系统' : '请填写以下信息以访问 NLink 资源管理平台' }}</p>
      </div>

      <!-- Registration / Login Card -->
      <div class="w-full max-w-md bg-white border border-outline-variant rounded-2xl p-5 shadow-sm space-y-5">
        <div class="space-y-4">
          
          <!-- Shared Field: Email -->
          <div class="space-y-1">
            <label class="text-[10px] font-black text-outline uppercase tracking-widest block pl-1">Email / ID</label>
            <div class="relative flex items-center bg-surface-container-low border border-transparent focus-within:border-primary/30 focus-within:bg-white rounded-xl transition-all">
              <span class="material-symbols-outlined absolute left-3 text-outline !text-xl">mail</span>
              <input v-model="authForm.email" type="email" class="w-full bg-transparent border-none py-3 pl-10 pr-4 text-sm font-medium focus:ring-0 placeholder:text-outline/40" :placeholder="authMode === 'login' ? '请输入您的账号' : '输入邮箱地址'">
            </div>
          </div>

          <!-- Register Specific: Verification Code -->
          <div v-if="authMode === 'register'" class="space-y-1">
            <label class="text-[10px] font-black text-outline uppercase tracking-widest block pl-1">Verification Code</label>
            <div class="flex gap-2">
              <div class="relative flex-grow flex items-center bg-surface-container-low border border-transparent focus-within:border-primary/30 focus-within:bg-white rounded-xl transition-all">
                <span class="material-symbols-outlined absolute left-3 text-outline !text-xl">verified_user</span>
                <input type="text" class="w-full bg-transparent border-none py-3 pl-10 pr-4 text-sm font-medium focus:ring-0 placeholder:text-outline/40" placeholder="验证码">
              </div>
              <button type="button" class="px-4 py-3 bg-surface-container-high text-primary font-black text-[10px] uppercase tracking-widest rounded-xl whitespace-nowrap active:bg-primary active:text-white transition-all">
                Send Code
              </button>
            </div>
          </div>

          <!-- Shared Field: Password -->
          <div class="space-y-1">
            <label class="text-[10px] font-black text-outline uppercase tracking-widest block pl-1">Password</label>
            <div class="relative flex items-center bg-surface-container-low border border-transparent focus-within:border-primary/30 focus-within:bg-white rounded-xl transition-all">
              <span class="material-symbols-outlined absolute left-3 text-outline !text-xl">lock</span>
              <input v-model="authForm.password" type="password" class="w-full bg-transparent border-none py-3 pl-10 pr-10 text-sm font-medium focus:ring-0 placeholder:text-outline/40" :placeholder="authMode === 'login' ? '请输入登录密码' : '设置登录密码'">
              <span class="material-symbols-outlined absolute right-3 text-outline !text-xl cursor-pointer hover:text-primary">visibility_off</span>
            </div>
          </div>

          <!-- Register Specific: Confirm Password -->
          <div v-if="authMode === 'register'" class="space-y-1">
            <label class="text-[10px] font-black text-outline uppercase tracking-widest block pl-1">Confirm Password</label>
            <div class="relative flex items-center bg-surface-container-low border border-transparent focus-within:border-primary/30 focus-within:bg-white rounded-xl transition-all">
              <span class="material-symbols-outlined absolute left-3 text-outline !text-xl">lock_reset</span>
              <input type="password" class="w-full bg-transparent border-none py-3 pl-10 pr-4 text-sm font-medium focus:ring-0 placeholder:text-outline/40" placeholder="再次确认密码">
            </div>
          </div>
        </div>

        <p v-if="authError" class="text-[11px] text-error font-bold italic text-center">{{ authError }}</p>

        <!-- Terms: Only for Register -->
        <div v-if="authMode === 'register'" class="flex items-start gap-2 pt-1 px-1">
          <input type="checkbox" id="terms" class="mt-0.5 rounded border-outline-variant text-primary focus:ring-primary/20">
          <label for="terms" class="text-[10px] leading-tight text-on-surface-variant font-medium">
            我已阅读并同意 <span class="text-primary font-bold">《服务协议》</span> 和 <span class="text-primary font-bold">《隐私政策》</span>。
          </label>
        </div>

        <button @click="handleAuth" class="w-full bg-primary text-white font-black text-sm py-4 rounded-xl shadow-lg shadow-primary/20 active:scale-[0.98] transition-transform">
          {{ authMode === 'login' ? 'Login' : 'Register' }}
        </button>

        <div v-if="authMode === 'login'" class="flex justify-center -mt-1">
          <button class="text-[11px] font-bold text-primary hover:underline">Forgot Password?</button>
        </div>
      </div>

      <!-- Footer Actions -->
      <div class="mt-8 text-center pb-8 space-y-12">
        <div class="flex items-center justify-center gap-2">
          <span class="text-xs text-outline font-medium">{{ authMode === 'login' ? '还没有账号？' : '已有账号？' }}</span>
          <button @click="authMode = authMode === 'login' ? 'register' : 'login'; authError = ''" 
                  class="text-xs font-black text-primary uppercase tracking-widest border-b-2 border-primary/20 hover:border-primary transition-all">
            {{ authMode === 'login' ? 'Create Account' : 'Back to Login' }}
          </button>
        </div>

        <!-- System Image -->
        <div class="w-full max-w-sm rounded-2xl overflow-hidden shadow-2xl relative group">
          <img src="https://images.unsplash.com/photo-1558494949-ef010cbdcc48?ixlib=rb-1.2.1&auto=format&fit=crop&w=400&q=80" 
               alt="Server" class="w-full h-40 object-cover grayscale group-hover:grayscale-0 transition-all duration-700">
          <div class="absolute inset-0 bg-gradient-to-t from-black/80 via-black/20 to-transparent flex items-end p-4">
            <p class="text-[10px] font-bold text-white leading-relaxed opacity-80">
              可靠的工业级网络连接方案，助力企业数字化转型。
            </p>
          </div>
        </div>

        <div class="inline-flex items-center gap-1.5 opacity-30 select-none">
          <span class="material-symbols-outlined !text-[14px]">verified_user</span>
          <span class="text-[9px] font-black uppercase tracking-[0.2em]">Secure Enterprise SSL Encryption</span>
        </div>
      </div>
    </main>

    <!-- Main Content Area -->
    <main v-else class="flex-1 overflow-y-auto pb-20 p-4 space-y-4">
      
      <!-- Tab: Devices -->
      <div v-if="currentTab === 'devices'" class="space-y-4">
        <div class="bg-white border border-outline-variant rounded-xl p-4 flex justify-between items-center shadow-sm">
          <div>
            <p class="text-xs text-outline mb-1 font-medium italic">当前在线设备</p>
            <p class="text-xl font-bold text-secondary">{{ onlineCount }} / {{ devices.length }}</p>
          </div>
          <button @click="showAddDevice = true" class="bg-primary text-white px-5 py-2 rounded-xl text-sm font-bold shadow-md active:scale-95 transition-transform">
            添加设备
          </button>
        </div>

        <div v-for="device in devices" :key="device.id" 
             class="bg-white border border-outline-variant rounded-xl overflow-hidden shadow-sm">
          <!-- Card Header -->
          <div class="p-3 flex justify-between items-center bg-surface-container-lowest">
            <div class="flex items-center gap-3">
              <div class="w-8 h-8 rounded bg-primary-fixed flex items-center justify-center text-primary">
                <span class="material-symbols-outlined !text-[20px]">{{ device.type }}</span>
              </div>
              <h3 class="font-bold text-sm text-on-surface">{{ device.name }}</h3>
            </div>
            <div class="flex items-center gap-1.5">
              <span class="w-2 h-2 rounded-full" :class="device.status === 'ONLINE' ? 'bg-secondary' : 'bg-outline'"></span>
              <span class="text-[10px] font-black tracking-widest" :class="device.status === 'ONLINE' ? 'text-secondary' : 'text-outline'">
                {{ device.status }}
              </span>
            </div>
          </div>
          
          <!-- Content Grid -->
          <div class="px-3 py-2 border-t border-surface-container grid grid-cols-2 gap-y-3 bg-white">
            <div class="flex flex-col">
              <span class="text-[9px] text-outline font-black uppercase tracking-wider mb-0.5">内网 IP</span>
              <span class="font-mono text-[13px] font-medium">{{ device.innerIp }}</span>
            </div>
            <div class="flex flex-col">
              <span class="text-[9px] text-outline font-black uppercase tracking-wider mb-0.5">操作系统</span>
              <span class="text-[13px] font-medium flex items-center gap-1">
                <span class="material-symbols-outlined !text-[14px]">desktop_windows</span> {{ device.os }}
              </span>
            </div>
            <div class="flex flex-col">
              <span class="text-[9px] text-outline font-black uppercase tracking-wider mb-0.5">外网 IP</span>
              <span class="font-mono text-[13px] font-medium">{{ device.outerIp }}</span>
            </div>
            <div class="flex flex-col">
              <span class="text-[9px] text-outline font-black uppercase tracking-wider mb-0.5">软件版本</span>
              <span class="font-mono text-[13px] font-medium">{{ device.version }}</span>
            </div>
            <div class="col-span-2 flex flex-col">
              <span class="text-[9px] text-outline font-black uppercase tracking-wider mb-0.5">IPv6 地址</span>
              <span class="font-mono text-[11px] font-medium break-all opacity-80">{{ device.ipv6 }}</span>
            </div>
          </div>

          <!-- Action Bar -->
          <div class="flex border-t border-surface-container h-12 divide-x divide-surface-container bg-surface-container-lowest/30">
            <button class="flex-1 flex flex-col items-center justify-center text-primary active:bg-surface-container-low transition-colors">
              <span class="material-symbols-outlined !text-[18px]">sync_alt</span>
              <span class="text-[9px] font-black uppercase">转发</span>
            </button>
            <button class="flex-1 flex flex-col items-center justify-center text-on-surface-variant active:bg-surface-container-low transition-colors">
              <span class="material-symbols-outlined !text-[18px]">edit</span>
              <span class="text-[9px] font-black uppercase">编辑</span>
            </button>
            <button @click="deleteDevice(device.id)" class="flex-1 flex flex-col items-center justify-center text-error active:bg-error-container/20 transition-colors">
              <span class="material-symbols-outlined !text-[18px]">delete</span>
              <span class="text-[9px] font-black uppercase">删除</span>
            </button>
            <button class="flex-1 flex flex-col items-center justify-center text-on-surface-variant active:bg-surface-container-low transition-colors">
              <span class="material-symbols-outlined !text-[18px]">restart_alt</span>
              <span class="text-[9px] font-black uppercase">重启</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Tab: Mesh -->
      <div v-if="currentTab === 'mesh'" class="space-y-4">
        <div class="bg-primary shadow-xl shadow-primary/20 text-white rounded-2xl p-5 relative overflow-hidden">
          <div class="relative z-10">
            <h2 class="text-lg font-black mb-1.5 tracking-tight">全球研发中心组网</h2>
            <div class="flex items-center gap-2 mb-6">
              <span class="bg-secondary-container text-on-secondary-container px-2 py-0.5 rounded text-[9px] font-black uppercase tracking-widest">Running</span>
              <span class="text-white/60 text-[10px] font-mono">NODE-ID: NL-9842-XF</span>
            </div>
            <div class="flex justify-between border-t border-white/10 pt-4">
              <div class="text-center">
                <p class="font-mono text-sm font-bold">10.0.0.1/24</p>
                <p class="text-[9px] font-black text-white/40 uppercase mt-0.5 tracking-widest">Subnet</p>
              </div>
              <div class="text-center">
                <p class="font-mono text-sm font-bold">AES-256</p>
                <p class="text-[9px] font-black text-white/40 uppercase mt-0.5 tracking-widest">Crypto</p>
              </div>
              <div class="text-center">
                <p class="font-mono text-sm font-bold text-secondary-container">12</p>
                <p class="text-[9px] font-black text-white/40 uppercase mt-0.5 tracking-widest">Nodes</p>
              </div>
            </div>
          </div>
          <span class="material-symbols-outlined absolute -right-6 -bottom-8 !text-[120px] opacity-10 rotate-12">hub</span>
        </div>

        <div class="flex justify-between items-center px-1">
          <h3 class="font-black text-[12px] uppercase text-outline tracking-widest">网络成员</h3>
          <button @click="showAddDevice = true" class="text-primary text-[11px] font-black uppercase flex items-center gap-1.5 hover:underline decoration-2 underline-offset-4">
            <span class="material-symbols-outlined !text-[14px]">add_circle</span> Add Device
          </button>
        </div>

        <div class="space-y-3">
          <div v-for="i in 5" :key="i" class="bg-white border border-outline-variant rounded-2xl p-4 flex items-center gap-4 active:bg-surface-container-low transition-all shadow-sm hover:border-primary/20">
            <div class="w-10 h-10 rounded-xl bg-surface-container-low flex items-center justify-center text-outline transition-colors">
              <span class="material-symbols-outlined !text-[22px]">{{ i % 2 === 0 ? 'dns' : 'laptop' }}</span>
            </div>
            <div class="flex-1 min-w-0">
              <div class="flex items-center justify-between mb-0.5">
                <h4 class="font-bold text-[14px] truncate text-on-surface">Member-Node-0{{ i }}</h4>
                <div class="flex items-center gap-1.5">
                   <div class="w-2 h-2 rounded-full bg-secondary animate-pulse"></div>
                   <span class="text-[9px] font-black text-secondary uppercase tracking-widest">Online</span>
                </div>
              </div>
              <p class="font-mono text-[11px] font-medium text-outline">10.0.0.{{ i }}</p>
            </div>
            <span class="material-symbols-outlined text-outline-variant">chevron_right</span>
          </div>
        </div>
      </div>

      <!-- Tab: Forwarding -->
      <div v-if="currentTab === 'forwarding'" class="space-y-4">
        <section class="bg-white border border-outline-variant p-4 rounded-xl flex justify-between items-center shadow-sm">
          <div>
            <p class="text-[10px] text-outline font-black uppercase mb-1 tracking-widest">活跃规则</p>
            <p class="text-2xl font-bold text-primary">{{ rules.length }}</p>
          </div>
          <div class="text-right">
            <p class="text-[10px] text-outline font-black uppercase mb-1 tracking-widest">流量趋势</p>
            <div class="flex items-center gap-1 text-secondary text-sm font-bold">
              <span class="material-symbols-outlined !text-[18px]">trending_up</span> 12.4 GB
            </div>
          </div>
        </section>

        <div v-for="rule in rules" :key="rule.id" 
             class="bg-white border border-outline-variant rounded-xl p-4 flex items-center relative active:bg-surface-container-low transition-colors shadow-sm group">
          <div class="w-10 h-10 rounded-xl flex items-center justify-center mr-4 shrink-0 transition-colors"
               :class="rule.status === 'active' ? 'bg-primary-fixed text-primary' : 'bg-surface-container text-outline'">
            <span class="material-symbols-outlined">sync_alt</span>
          </div>
          <div class="flex-grow min-w-0">
            <div class="flex justify-between items-center mb-1.5">
              <span class="font-bold text-[15px] truncate pr-2 text-on-surface">{{ rule.name }}</span>
              <span class="text-[9px] px-1.5 py-0.5 rounded font-black tracking-tighter"
                    :class="rule.protocol === 'TCP' ? 'bg-secondary-container text-on-secondary-container' : 'bg-primary-container text-white'">
                {{ rule.protocol }}
              </span>
            </div>
            <div class="flex items-center gap-2 text-outline text-xs">
              <div class="flex items-center gap-1 font-mono font-medium">
                <span class="material-symbols-outlined !text-[14px]">login</span> {{ rule.localPort }}
              </div>
              <span class="material-symbols-outlined !text-[12px] opacity-40">arrow_forward</span>
              <div class="flex items-center gap-1 font-mono font-medium truncate">
                <span class="material-symbols-outlined !text-[14px]">dns</span> {{ rule.targetIp }}:{{ rule.targetPort }}
              </div>
            </div>
          </div>
          <button @click.stop="deleteRule(rule.id)" class="ml-4 text-error opacity-0 group-hover:opacity-100 transition-opacity p-2">
            <span class="material-symbols-outlined !text-xl">delete</span>
          </button>
          <span class="material-symbols-outlined text-outline-variant ml-2">chevron_right</span>
        </div>

        <div class="bg-primary-fixed/50 p-4 rounded-xl flex items-start gap-4 border border-primary/10">
          <span class="material-symbols-outlined text-primary">info</span>
          <div>
            <p class="text-[10px] font-black text-primary mb-1 uppercase tracking-widest">安全提醒</p>
            <p class="text-xs text-on-surface-variant leading-relaxed">
              所有公网暴露端口建议开启双重认证，并定期检查未使用的转发规则。
            </p>
          </div>
        </div>
      </div>

      <!-- Tab: Profile -->
      <div v-if="currentTab === 'profile'" class="space-y-6">
        <div class="flex items-center gap-5 p-4 pt-6">
          <div class="w-16 h-16 rounded-3xl bg-primary shadow-xl shadow-primary/20 flex items-center justify-center text-white ring-4 ring-white">
            <span class="material-symbols-outlined !text-[40px]">account_circle</span>
          </div>
          <div class="space-y-0.5">
            <h2 class="text-xl font-black text-on-surface tracking-tight">{{ currentUser.email }}</h2>
            <p class="text-outline text-xs font-mono font-medium tracking-tighter">NODE ID: {{ currentUser.id || 'NL-USER-CUSTOM' }}</p>
          </div>
        </div>

        <div class="space-y-4 px-1">
          <div class="bg-white border border-outline-variant rounded-2xl overflow-hidden shadow-sm">
            <div v-for="item in ['账号安全', '系统设置']" :key="item" 
                 class="flex items-center justify-between p-4 active:bg-surface-container-low transition-colors border-b last:border-0 border-surface-container">
              <div class="flex items-center gap-4">
                <div class="w-8 h-8 rounded-lg bg-surface-container-low flex items-center justify-center text-outline">
                  <span class="material-symbols-outlined !text-[20px]">{{ item === '账号安全' ? 'security' : 'settings' }}</span>
                </div>
                <span class="text-[15px] font-bold text-on-surface-variant">{{ item }}</span>
              </div>
              <span class="material-symbols-outlined text-outline-variant">chevron_right</span>
            </div>
          </div>

          <div class="bg-white border border-outline-variant rounded-2xl overflow-hidden shadow-sm">
            <div v-for="item in ['关于 NLink', '检查更新']" :key="item" 
                 class="flex items-center justify-between p-4 active:bg-surface-container-low transition-colors border-b last:border-0 border-surface-container">
              <div class="flex items-center gap-4">
                <div class="w-8 h-8 rounded-lg bg-surface-container-low flex items-center justify-center text-outline">
                  <span class="material-symbols-outlined !text-[20px]">{{ item === '关于 NLink' ? 'info' : 'update' }}</span>
                </div>
                <span class="text-[15px] font-bold text-on-surface-variant">{{ item }}</span>
              </div>
              <div class="flex items-center gap-2">
                <span v-if="item === '检查更新'" class="bg-error text-white px-2 py-0.5 rounded text-[9px] font-black tracking-widest">NEW</span>
                <span class="material-symbols-outlined text-outline-variant">chevron_right</span>
              </div>
            </div>
          </div>
          
          <button @click="handleLogout" class="w-full h-14 bg-surface-container-lowest border border-outline-variant text-error font-black text-sm rounded-2xl active:bg-error-container/10 transition-colors shadow-sm flex items-center justify-center gap-2 mt-4 hover:border-error/30">
            <span class="material-symbols-outlined !text-xl">logout</span>
            LOGOUT SYSTEM
          </button>
        </div>
      </div>

    </main>

    <!-- FAB for Forwarding -->
    <button v-if="currentTab === 'forwarding'"
            @click="showAddRule = true"
            class="fixed bottom-20 right-6 w-14 h-14 bg-primary text-white rounded-full shadow-2xl flex items-center justify-center z-40 active:scale-90 transition-transform">
      <span class="material-symbols-outlined !text-[32px]">add</span>
    </button>

    <!-- Bottom Navigation Bar -->
    <nav v-if="isLoggedIn" class="bg-white border-t border-outline-variant h-14 fixed bottom-0 left-0 right-0 max-w-md mx-auto z-50 flex justify-around items-center safe-area-bottom shadow-[0_-4px_20px_rgba(0,0,0,0.05)]">
      <button v-for="tab in tabs" :key="tab.id" 
              @click="currentTab = tab.id"
              class="flex-1 flex flex-col items-center justify-center transition-all duration-300 relative"
              :class="currentTab === tab.id ? 'text-primary' : 'text-outline/80 scale-95 opacity-70'">
        <span class="material-symbols-outlined" :class="{ 'fill-[1]': currentTab === tab.id }">{{ tab.icon }}</span>
        <span class="text-[10px] font-bold mt-0.5 tracking-tight">{{ tab.name }}</span>
        <div v-if="currentTab === tab.id" class="absolute -top-1 w-1 h-1 bg-primary rounded-full shadow-[0_0_8px_var(--color-primary)]"></div>
      </button>
    </nav>

    <!-- Modals -->
    <div v-if="showAddDevice" class="fixed inset-0 bg-black/60 z-[100] flex items-end sm:items-center justify-center p-0 sm:p-4">
      <div class="bg-white w-full sm:max-w-md rounded-t-3xl sm:rounded-3xl p-6 space-y-4 shadow-2xl">
        <div class="flex justify-between items-center mb-2">
          <h2 class="text-xl font-bold">添加新设备</h2>
          <button @click="showAddDevice = false" class="material-symbols-outlined text-outline">close</button>
        </div>
        <div class="space-y-4">
          <div class="space-y-1">
            <label class="text-xs font-bold text-outline uppercase">设备名称</label>
            <input v-model="newDevice.name" type="text" class="w-full bg-surface-container-low border-b border-outline-variant p-2 text-sm focus:border-primary outline-none" placeholder="例如：我的电脑">
          </div>
          <div class="space-y-1">
            <label class="text-xs font-bold text-outline uppercase">内网 IP</label>
            <input v-model="newDevice.innerIp" type="text" class="w-full bg-surface-container-low border-b border-outline-variant p-2 text-sm focus:border-primary outline-none" placeholder="例如：192.168.1.10">
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-1">
              <label class="text-xs font-bold text-outline uppercase">操作系统</label>
              <select v-model="newDevice.os" class="w-full bg-surface-container-low border-b border-outline-variant p-2 text-sm focus:border-primary outline-none">
                <option>Windows</option>
                <option>Linux</option>
                <option>macOS</option>
                <option>Android</option>
                <option>iOS</option>
              </select>
            </div>
            <div class="space-y-1">
              <label class="text-xs font-bold text-outline uppercase">图标</label>
              <select v-model="newDevice.type" class="w-full bg-surface-container-low border-b border-outline-variant p-2 text-sm focus:border-primary outline-none">
                <option value="desktop_windows">电脑</option>
                <option value="dns">NAS / 服务器</option>
                <option value="laptop">笔记本</option>
                <option value="smartphone">手机</option>
                <option value="router">路由器</option>
              </select>
            </div>
          </div>
          <button @click="addDevice" class="w-full bg-primary text-white py-3 rounded-xl font-bold mt-4 shadow-lg shadow-primary/20">确认添加</button>
        </div>
      </div>
    </div>

    <!-- Add Rule Modal -->
    <div v-if="showAddRule" class="fixed inset-0 bg-white z-[100] flex flex-col max-w-md mx-auto">
      <header class="bg-white border-b border-outline-variant h-12 flex items-center justify-between px-4 sticky top-0 z-50">
        <div class="flex items-center gap-2">
          <button @click="showAddRule = false" class="material-symbols-outlined text-outline">arrow_back</button>
          <h1 class="text-lg font-bold">新建端口转发</h1>
        </div>
        <button @click="addRule" class="text-primary font-bold">提交</button>
      </header>
      <div class="flex-1 overflow-y-auto p-4 space-y-4 bg-background">
        <section class="bg-white rounded-xl border border-outline-variant overflow-hidden">
          <div class="p-3 bg-surface-container-low flex items-center gap-2 border-b border-outline-variant">
            <span class="material-symbols-outlined text-primary !text-lg">info</span>
            <span class="text-sm font-bold">基础配置</span>
          </div>
          <div class="p-4 space-y-4">
            <div class="space-y-1">
              <label class="text-[10px] font-bold text-outline uppercase">转发名称</label>
              <input v-model="newRule.name" type="text" class="w-full border-b border-outline-variant py-2 text-sm outline-none" placeholder="请输入外部映射名称">
            </div>
            <div class="space-y-1">
              <label class="text-[10px] font-bold text-outline uppercase">本地端口</label>
              <input v-model="newRule.localPort" type="text" class="w-full border-b border-outline-variant py-2 text-sm outline-none font-mono" placeholder="范围: 1-65535">
            </div>
            <div class="space-y-1">
              <label class="text-[10px] font-bold text-outline uppercase">协议类型</label>
              <div class="flex gap-2 pt-1">
                <button v-for="p in ['TCP', 'UDP', 'Both']" :key="p" 
                        @click="newRule.protocol = p"
                        class="flex-1 py-1.5 rounded-lg text-xs font-bold border transition-all"
                        :class="newRule.protocol === p ? 'bg-primary border-primary text-white' : 'border-outline-variant text-outline'">
                  {{ p }}
                </button>
              </div>
            </div>
          </div>
        </section>

        <section class="bg-white rounded-xl border border-outline-variant overflow-hidden">
          <div class="p-3 bg-surface-container-low flex items-center gap-2 border-b border-outline-variant">
            <span class="material-symbols-outlined text-secondary !text-lg">near_me</span>
            <span class="text-sm font-bold">目标端配置</span>
          </div>
          <div class="p-4 space-y-4">
            <div class="space-y-1">
              <label class="text-[10px] font-bold text-outline uppercase">目标地址 (IP)</label>
              <input v-model="newRule.targetIp" type="text" class="w-full border-b border-outline-variant py-2 text-sm outline-none font-mono" placeholder="例如: 192.168.1.100">
            </div>
            <div class="space-y-1">
              <label class="text-[10px] font-bold text-outline uppercase">目标端口</label>
              <input v-model="newRule.targetPort" type="text" class="w-full border-b border-outline-variant py-2 text-sm outline-none font-mono" placeholder="例如: 80">
            </div>
          </div>
        </section>

        <div class="p-4 bg-surface-container-low rounded-xl border-l-4 border-primary text-xs leading-relaxed italic opacity-80">
          注意：确保目标设备防火墙已允许入站流量。建议先测试连通性。
        </div>
      </div>
      <div class="p-4 bg-white border-t border-outline-variant flex gap-4">
        <button @click="showAddRule = false" class="flex-1 py-3 bg-surface-container text-outline font-bold rounded-xl">重置</button>
        <button @click="addRule" class="flex-[2] py-3 bg-primary text-white font-bold rounded-xl shadow-lg shadow-primary/20">确认创建</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.fill-\[1\] {
  font-variation-settings: 'FILL' 1;
}
</style>
