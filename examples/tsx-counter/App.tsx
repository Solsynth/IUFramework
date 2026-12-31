import { signal, Row, Column, Text, Button, PrimaryButton } from "iuf";

export function App() {
  const count = signal(0);

  return (
    <Column class="w-full h-full items-center justify-center gap-4 p-4">
      <Text class="text-5xl font-bold">{count()}</Text>
      <Row class="gap-2">
        <Button onClick={() => count.update((n: number) => n - 1)}>−</Button>
        <Button onClick={() => count.set(0)} disabled={count() === 0}>Reset</Button>
        <PrimaryButton onClick={() => count.set(count() + 1)}>+</PrimaryButton>
      </Row>
      <Text class="text-xs text-muted">Written in TSX · rendered by IUF</Text>
    </Column>
  );
}
