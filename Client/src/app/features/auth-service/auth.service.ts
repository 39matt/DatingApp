// import { Injectable, inject, signal, computed } from '@angular/core';
// import { CookieService } from 'ngx-cookie-service';
// import {Router} from '@angular/router';
//
// @Injectable({ providedIn: 'root' })
// export class AuthService {
//   private router = inject(Router);
//   private cookies = inject(CookieService);
//
//   username = signal(this.cookies.get('username'));
//
//   setAuth(username: string) {
//     this.cookies.set('username', username, 7, '/');
//     this.username.set(username);
//   }
//
//   clearAuth() {
//     this.cookies.delete('username', '/');
//     this.username.set('');
//   }
//
//   isLoggedIn(): boolean {
//     const loggedIn = !!this.username();
//     if (!loggedIn) {
//       this.router.navigate(['/login']);
//     }
//     return loggedIn;
//   }
// }
