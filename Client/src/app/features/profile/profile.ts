import { Component, inject, signal, OnInit } from '@angular/core';
import { HeaderComponent } from '../../components/header/header.component';
import { HttpClient } from '@angular/common/http';
import { CookieService } from 'ngx-cookie-service';
import { IUser } from '../../models/user.model';
import {IInterest} from '../../models/interest.model';

@Component({
  selector: 'app-profile',
  standalone: true,
  templateUrl: './profile.html',
  imports: [HeaderComponent],
})
export class ProfilePage implements OnInit {
  private http = inject(HttpClient);
  private cookies = inject(CookieService);

  profile = signal<IUser | null>(null);
  interests = signal<IInterest[]>([]);
  selectedInterestNames = signal<Set<string>>(new Set());

  ngOnInit() {
    this.getProfile();
    this.getInterests();
    this.getUserInterests();
  }

  getProfile() {
    const username = this.cookies.get('username');

    this.http
      .post<{ profile: IUser }>('http://localhost:8080/get-profile', { username })
      .subscribe({
        next: (response) => {
          this.profile.set(response.profile);
        },
        error: (error) => console.error('Failed to load profile:', error),
      });
  }

  getInterests() {
    this.http
      .get<{ interests: IInterest[] }>('http://localhost:8080/get-all-interests', )
      .subscribe({
        next: (response) => {
            this.interests.set(response.interests);
        },
        error: (error) => console.error('Failed to load interests:', error),
      });
  }

  getUserInterests() {
    const username = this.cookies.get('username');

    this.http
      .post<{ interests: IInterest[] }>('http://localhost:8080/get-user-interests', { username })
      .subscribe({
        next: (response) => {
          const interests = response.interests ?? [];
          const names = new Set(interests.map((i) => i.name));
          this.selectedInterestNames.set(names);
        },
        error: (error) => console.error('Failed to load interests:', error),
      });
  }

  toggleInterest(interestName: string): void {
    const selected = new Set(this.selectedInterestNames());
    if (selected.has(interestName)) {
      selected.delete(interestName);
    } else {
      selected.add(interestName);
    }
    this.selectedInterestNames.set(selected);
  }

  isInterestSelected(interestName: string): boolean {
    return this.selectedInterestNames().has(interestName);
  }

  updateName(value: string) {
    this.profile.update((p) => (p ? { ...p, name: value } : p));
  }

  updateSurname(value: string) {
    this.profile.update((p) => (p ? { ...p, surname: value } : p));
  }

  updateAge(value: number) {
    this.profile.update((p) => (p ? { ...p, age: value } : p));
  }

  updateProfile() {
    const updated = this.profile();
    if (!updated) return;

    const payload = {
      name: updated.name,
      surname: updated.surname,
      age: updated.age,
      password: updated.password,
      username: updated.username,
    };

    console.log('Saving profile:', payload, Array.from(this.selectedInterestNames()));

    this.http
      .patch('http://localhost:8080/update-profile', {"user": payload, "interests": Array.from(this.selectedInterestNames())})
      .subscribe({
        next: () => console.log('Profile updated successfully'),
        error: (err) => console.error('Failed to update profile:', err),
      });
  }
}
