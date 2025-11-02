import {Component, inject, Input} from '@angular/core';
import {Heart, LucideAngularModule, X} from 'lucide-angular';
import {CookieService} from 'ngx-cookie-service';
import {HttpClient} from '@angular/common/http';
import {Router} from '@angular/router';

@Component({
  selector: 'user-card-buttons',
  templateUrl: './user-card-buttons.component.html',
  standalone: true,
  imports: [LucideAngularModule],
})
export class UserCardButtonsComponent {
  @Input() cardUsername: string = "";

  cookies = inject(CookieService);
  http = inject(HttpClient);
  router = inject(Router);

  readonly IconHeart = Heart;
  readonly IconX = X;

  sendLike() {
    const username = this.cookies.get('username');

    this.http
      .post('http://localhost:8080/send-like', {
        from: username,
        to: this.cardUsername
      })
      .subscribe({
        next: () => {
          setTimeout(()=>{
            window.location.reload();
          }, 3000);
        },
        error: (error) => console.error('Failed to like profile:', error),
      });
  }

  sendPass() {
    const username = this.cookies.get('username');

    this.http
      .post('http://localhost:8080/send-pass', {
        from: username,
        to: this.cardUsername
      })
      .subscribe({
        next: () => {
          setTimeout(()=>{
            window.location.reload();
          }, 3000);             },
        error: (error) => console.error('Failed to pass profile:', error),
      });
  }
}
