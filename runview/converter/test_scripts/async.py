import asyncio
import time


async def fetch_data(task_id, delay):
  print(f"Task {task_id}: Starting...")
  await asyncio.sleep(delay)  # Non-blocking pause
  print(f"Task {task_id}: Done!")
  return f"Result {task_id}"


async def main():
  start = time.time()

  # Run multiple coroutines concurrently
  results = await asyncio.gather(
      fetch_data(1, delay=0.5),
      fetch_data(2, delay=0.25),
  )

  print(f"Results: {results}")

# Entry point for the event loop
asyncio.run(main())

#test: Task 1: Starting...
#test: Task 2: Starting...
#test: Task 2: Done!
#test: Task 1: Done!
#test: Results: ['Result 1', 'Result 2']

# This checks that the temp functions used in converting comprehensions
# handle async correctly.
async def comp_func():
    async_comp = [x for x in await fetch_data(5, delay=0.5)]
    print(async_comp)
asyncio.run(comp_func())
#test: Task 5: Starting...
#test: Task 5: Done!
#test: ['R', 'e', 's', 'u', 'l', 't', ' ', '5']
