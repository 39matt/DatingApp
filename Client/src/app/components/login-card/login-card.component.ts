import {Component, inject, signal} from '@angular/core';
import {Router} from '@angular/router';
import {HttpClient} from '@angular/common/http';
import {CookieService} from 'ngx-cookie-service';
// import {AuthService} from '../../features/auth-service/auth.service';

@Component({
  selector: 'login-card',
  templateUrl: './login-card.component.html',
  imports:[]
})
export class LoginCardComponent {
  private router = inject(Router);
  private http = inject(HttpClient);
  // private authService = inject(AuthService);
  private cookies = inject(CookieService);
  username = signal('');
  password = signal('');
  message = signal('');

  onLoginClick() {
    const body = {
      username: this.username(),
      password: this.password(),
    };
    this.http.post('http://localhost:8080/login', body).subscribe({
      next: (res: any) => {
        this.message.set(res.message ?? 'Successfully logged in!');
        // this.authService.setAuth(this.username())
        this.cookies.set('username', this.username(), 7, '/');
        setTimeout(()=>{
          this.router.navigate(['/home']);
        }, 2000)
      },
      error: (err) => this.message.set(err.error ?? 'Failed to log in')
    });

  }
}
