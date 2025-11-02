import { Routes } from '@angular/router';
import {App} from './app';
import {RegisterPage} from './features/register/register';
import {HomePage} from './features/home/home';
import {LoginPage} from './features/login/login';
import {authGuard} from './guards/auth.guard';
import {ProfilePage} from './features/profile/profile';

export const routes: Routes = [
  { path: '', redirectTo: 'home', pathMatch: 'full' },
  { path: 'login', component: LoginPage },
  { path: 'register', component: RegisterPage },
  { path: 'home', component: HomePage, canActivate: [authGuard] },
  { path: 'profile', component: ProfilePage }

];
