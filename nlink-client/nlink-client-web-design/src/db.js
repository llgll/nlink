import Dexie from 'dexie';

export const db = new Dexie('NLinkDB');

db.version(1).stores({
  devices: '++id, name, type, innerIp, outerIp, os, version, ipv6, status',
  rules: '++id, name, protocol, localPort, targetIp, targetPort, status, targetDeviceId',
  users: '++id, &email, password'
});

// Initialize with some seed data if empty
db.on('populate', () => {
  db.devices.bulkAdd([
    {
      name: '设备A - 家里电脑',
      type: 'desktop_windows',
      innerIp: '10.10.0.1',
      outerIp: '120.36.xx.xx',
      os: 'Windows',
      version: 'v1.2.3',
      ipv6: 'fe80::4912:a5ff:fe0e:39e0',
      status: 'ONLINE'
    },
    {
      name: '设备B - 家里NAS',
      type: 'dns',
      innerIp: '10.10.0.2',
      outerIp: '---',
      os: 'Linux',
      version: 'v1.2.1',
      ipv6: '---',
      status: 'OFFLINE'
    }
  ]);

  db.rules.bulkAdd([
    {
      name: 'NAS-Server-TCP',
      protocol: 'TCP',
      localPort: '8080',
      targetIp: '192.168.1.100',
      targetPort: '80',
      status: 'active'
    },
    {
      name: 'Gaming-UDP',
      protocol: 'UDP',
      localPort: '30005',
      targetIp: '192.168.1.150',
      targetPort: '30005',
      status: 'active'
    }
  ]);
});
