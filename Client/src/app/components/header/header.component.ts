import {Component, computed, inject, signal} from '@angular/core';
import {Router} from '@angular/router';
import {CookieService} from 'ngx-cookie-service';

@Component({
  selector: 'app-header',
  templateUrl: './header.component.html',
})
export class HeaderComponent {
  private router = inject(Router);
  private cookies = inject(CookieService);

  username = signal(this.cookies.get('username'));
  isLoggedIn = computed(() => !!this.username());
  showDropdown = signal(false);

  logout() {
    this.cookies.delete('username', '/');
    this.router.navigate(['/login']);
  }

  navigateToRegister() {
    this.router.navigate(["/register"]);
  }
  navigateToLogin() {
    this.router.navigate(["/login"]);
  }
  navigateToProfile() {
    this.router.navigate(["/profile"]);
  }
  navigateToHome() {
    this.router.navigate(["/home"]);
  }

  toggleDropdown() {
    this.showDropdown.update(v => !v);
  }
}
