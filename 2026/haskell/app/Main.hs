module Main (main) where

import qualified Day01.Solution as Day01
import qualified Day02.Solution as Day02
import System.Environment (getArgs)
import System.Exit (die)
import System.IO (readFile')
import System.IO.Error (tryIOError)

main :: IO ()
main = do
  args <- getArgs
  (solve, path) <- case args of
    ["--day", "2"] -> pure (Day02.solve, "../inputs/day02/input.txt")
    ["--day", "2", input] -> pure (Day02.solve, input)
    [] -> pure (Day01.solve, "../inputs/day01/input.txt")
    [input] -> pure (Day01.solve, input)
    _ -> die "Usage: aoc2026 [--day 2] [input-path]"
  result <- tryIOError (readFile' path)
  input <- either (die . show) pure result
  case solve input of
    Left message -> die message
    Right (part1, part2) -> do
      putStrLn ("Part 1: " ++ show part1)
      mapM_ (\answer -> putStrLn ("Part 2: " ++ show answer)) part2
