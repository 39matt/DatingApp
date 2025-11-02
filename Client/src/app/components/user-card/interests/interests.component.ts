import {Component, inject, Input, signal} from '@angular/core';
import {IInterest} from '../../../models/interest.model';
import {LucideAngularModule} from 'lucide-angular';
import {CookieService} from 'ngx-cookie-service';

@Component({
  selector: 'app-interests',
  templateUrl: './interests.component.html',
  imports: [
    LucideAngularModule
  ]
})
export class InterestsComponent {
  @Input() interests!: IInterest[];
  @Input() userInterests!: IInterest[];

  isSharedInterest(interest: IInterest): boolean {
    return this.userInterests?.some(
      (ui) => ui.name === interest.name
    ) ?? false;
  }

  getBackgroundColor(interest: IInterest): string {
    return this.isSharedInterest(interest)
      ? `${interest.color}bb`
      : `${interest.color}20`;
  }

  getTextColor(interest: IInterest): string {
    return this.isSharedInterest(interest) ? 'white' : 'inherit';
  }
}
