import {Component, Input, signal} from '@angular/core';
import {UserCardButtonsComponent} from './buttons/user-card-buttons.component';
import {InterestsComponent} from './interests/interests.component';
import {IUser} from '../../models/user.model';
import {IRecommendation} from '../../models/recommendation.model';
import {IInterest} from '../../models/interest.model';
import {LucideAngularModule, User, X} from 'lucide-angular';

@Component({
  selector: 'user-card',
  templateUrl: './user-card.component.html',
  imports: [UserCardButtonsComponent, InterestsComponent, LucideAngularModule]
})

export class UserCardComponent {

  @Input() user!: IRecommendation;
  @Input() userInterests!: IInterest[];
  profilePicture = signal("example.avif");
}
