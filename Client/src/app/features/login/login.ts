import {Component} from '@angular/core';
import {RegisterCardComponent} from '../../components/register-card/register-card.component';
import {LoginCardComponent} from '../../components/login-card/login-card.component';

@Component({
  selector: 'register',
  templateUrl: './login.html',
  imports: [
    LoginCardComponent
  ]
})
export class LoginPage {

}
