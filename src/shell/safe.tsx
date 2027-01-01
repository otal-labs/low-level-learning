import { Component, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { words } from "../lib/store";

/** A mistake of ours in one panel takes that panel away, and not the whole window with what is written in the others. */
export class Safe extends Component<{ children: ReactNode }, { error: unknown }> {
  override state = { error: null as unknown };
  static getDerivedStateFromError = (error: unknown) => ({ error });

  override render() {
    if (!this.state.error) return this.props.children;
    return (
      <div role="alert" className="px-8 pt-12">
        <h2 className="text-[19px] font-[620]">This part of the window stopped working</h2>
        <p className="mt-2 mb-5 text-[15px] leading-relaxed text-muted-foreground select-text">
          Your code is saved. {words(this.state.error)}
        </p>
        <Button size="pill-sm" onClick={() => this.setState({ error: null })}>
          Show it again
        </Button>
      </div>
    );
  }
}
