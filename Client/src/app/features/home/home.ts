import {Component, inject, OnInit, signal} from '@angular/core';
import {LucideAngularModule} from 'lucide-angular';
import {UserCardComponent} from '../../components/user-card/user-card.component';
import {HeaderComponent} from '../../components/header/header.component';
import {HttpClient} from '@angular/common/http';
import {CookieService} from 'ngx-cookie-service';
import {IInterest} from '../../models/interest.model';
import {IRecommendation} from '../../models/recommendation.model';
import {IUser} from '../../models/user.model';

@Component({
  selector: 'home',
  imports: [UserCardComponent, LucideAngularModule, HeaderComponent],
  templateUrl: './home.html',
})
export class HomePage implements OnInit {
  private http = inject(HttpClient);
  private cookies = inject(CookieService);

  userInterests = signal<IInterest[]>([]);
  recommendations = signal<IRecommendation[]>([]);
  matches = signal<IUser[]>([]);

  ngOnInit() {
    this.getRecommendedUsers();
    this.getProfile();
    this.getMatches();
  }

  getRecommendedUsers() {
    const username = this.cookies.get('username');

    this.http.post<{recommendations: IRecommendation[]}>('http://localhost:8080/get-recommendations', { username, limit: 5})
      .subscribe({
        next: data => {
          this.recommendations.set(data.recommendations);
        },
        error: error => { console.error('Failed to load recommendations:', error) }
      })
  }

  getProfile() {
    const username = this.cookies.get('username');

    this.http
      .post<{ interests: IInterest[] }>('http://localhost:8080/get-user-interests', { username })
      .subscribe({
        next: (response) => {
          const interests = response.interests ?? [];
          this.userInterests.set(interests);
        },
        error: (error) => console.error('Failed to load profile:', error),
      });
  }

  getMatches() {
    const username = this.cookies.get('username');

    this.http
      .post<{ matches: IUser[] }>('http://localhost:8080/get-matches', { username })
      .subscribe({
        next: (response) => {
          this.matches.set(response.matches ?? []);
        },
        error: (error) => console.error('Failed to load matches:', error),
      });
  }
}
