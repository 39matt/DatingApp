import {IInterest} from './interest.model';

export interface IUser {
  id: number;
  username: string;
  password: string;
  name: string;
  surname: string;
  age: number;
  interests: IInterest[];
}
