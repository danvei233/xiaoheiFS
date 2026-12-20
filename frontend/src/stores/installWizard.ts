import { defineStore } from 'pinia';

export type Driver = 'sqlite' | 'mysql' | 'postgres';

const connection = (port: number, user: string, params: string) => ({
  host: '127.0.0.1', port, user, pass: '', dbName: '', params
});

export const useInstallWizardStore = defineStore('installWizard', {
  state: () => ({
    dbType: 'mysql' as Driver,
    sqlitePath: './data/app.db',
    mysql: connection(3306, 'root', 'charset=utf8mb4&parseTime=true&loc=Local'),
    postgres: connection(5432, 'postgres', 'sslmode=prefer'),
    siteName: '', siteUrl: window.location.origin,
    adminUser: 'admin', adminPath: ''
  }),
  getters: {
    db(state) {
      const type = state.dbType;
      if (type === 'sqlite') return { type, path: state.sqlitePath.trim() };
      const db = state[type];
      const addr = db.host.trim().replace(/^\[|\]$/g, '');
      const host = addr.includes(':') ? '[' + addr + ']' : addr;
      const target = host + ':' + db.port;
      const user = db.user.trim();
      const params = db.params.trim().replace(/^\?/, '');
      const suffix = '/' + encodeURIComponent(db.dbName.trim()) + (params ? '?' + params : '');
      // go-sql-driver/mysql parses the credentials literally. pgx accepts a URL.
      const dsn = type === 'mysql'
        ? user + ':' + db.pass + '@tcp(' + target + ')' + suffix
        : 'postgresql://' + encodeURIComponent(user) + ':' + encodeURIComponent(db.pass) + '@' + target + suffix;
      return { type, dsn };
    }
  }
});
