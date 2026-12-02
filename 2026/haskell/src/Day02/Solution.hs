module Day02.Solution (solve, programDistance, rearrangeProgram) where

import Aoc.Parse (trimLine)
import Control.Monad (foldM)
import Data.List (elemIndex, maximumBy)
import qualified Data.Map.Strict as Map
import Data.Ord (comparing)

solve :: String -> Either String (Integer, Maybe Integer)
solve input = do
  let waypoints = "roygbv"
      program = trimLine input
  part1 <- programDistance waypoints 0 program
  rearranged <- rearrangeProgram waypoints 0 program
  part2 <- programDistance waypoints 0 rearranged
  pure (toInteger part1, Just (toInteger part2))

-- | Compute the total distance for a program from a zero-based starting index.
programDistance :: String -> Int -> String -> Either String Int
programDistance waypoints start program
  | start < 0 || start >= trackLength = Left "Starting index is outside the track."
  | otherwise = snd <$> foldM advance (start, 0) program
  where
    trackLength = length waypoints

    advance (position, total) instruction = do
      distance <- distanceTo waypoints position instruction
      let nextPosition = (position + distance) `mod` trackLength
          nextTotal = total + distance
      nextTotal `seq` Right (nextPosition, nextTotal)

rearrangeProgram :: String -> Int -> String -> Either String String
rearrangeProgram waypoints start program
  | start < 0 || start >= trackLength = Left "Starting index is outside the track."
  | otherwise = go start counts
  where
    trackLength = length waypoints
    counts = Map.fromListWith (+) [(instruction, 1 :: Int) | instruction <- program]

    go position remaining
      | Map.null remaining = Right []
      | otherwise = do
          choices <- traverse (score position) (Map.keys remaining)
          let (instruction, distance) = maximumBy (comparing snd) choices
              nextPosition = (position + distance) `mod` trackLength
              nextRemaining = Map.update decrement instruction remaining
          (instruction :) <$> go nextPosition nextRemaining

    score position instruction = (,) instruction <$> distanceTo waypoints position instruction

    decrement 1 = Nothing
    decrement count = Just (count - 1)

distanceTo :: String -> Int -> Char -> Either String Int
distanceTo waypoints position instruction =
  let (before, after) = splitAt (position + 1) waypoints
  in case elemIndex instruction (after ++ before) of
    Nothing -> Left ("No waypoint for instruction " ++ show instruction)
    Just offset -> Right (offset + 1)
