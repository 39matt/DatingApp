import {Component, inject, signal} from '@angular/core';
import {HttpClient, HttpResponse} from '@angular/common/http';
import {Router} from '@angular/router';

@Component({
  selector: 'register-card',
  templateUrl: './register-card.component.html',
})
export class RegisterCardComponent {
  private router = inject(Router);
  private http = inject(HttpClient);
  username = signal('');
  password = signal('');
  message = signal('');

  onRegisterClick() {
    const body = {
      username: this.username(),
      password: this.password(),
    };
    this.http.post('http://localhost:8080/register', body).subscribe({
      next: (res: any) => {
        this.message.set(res.message ?? 'Registered!');
        setTimeout(()=>{
          this.router.navigate(['/login']);
        }, 2000)
      },
      error: () => this.message.set('Registration failed.')
    });

  }
}
