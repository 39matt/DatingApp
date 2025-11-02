import { Component, signal } from '@angular/core';
import {LucideAngularModule} from 'lucide-angular';
import {RouterOutlet} from '@angular/router';

@Component({
  selector: 'app-root',
  imports: [LucideAngularModule, RouterOutlet],
  templateUrl: './app.html',
  styleUrl: './app.css'
})
export class App {
}
