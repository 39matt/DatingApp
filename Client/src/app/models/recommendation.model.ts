import {IInterest} from './interest.model';

export interface IRecommendation {
  username: string;
  name: string;
  surname: string;
  age: number;
  interests: IInterest[];
  commonInterests: number;
  sharedInterests: IInterest[];
}
