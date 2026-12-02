module Day02.Solution (solve, programDistance) where

import Aoc.Parse (trimLine)
import Control.Monad (foldM)
import Data.List (elemIndex)

solve :: String -> Either String (Integer, Maybe Integer)
solve input = do
  distance <- programDistance "roygbv" 0 (trimLine input)
  pure (toInteger distance, Nothing)

-- | Compute the total distance for a program from a zero-based starting index.
programDistance :: String -> Int -> String -> Either String Int
programDistance waypoints start program
  | start < 0 || start >= trackLength = Left "Starting index is outside the track."
  | otherwise = snd <$> foldM advance (start, 0) program
  where
    trackLength = length waypoints

    advance (position, total) instruction =
      let (before, after) = splitAt (position + 1) waypoints
      in case elemIndex instruction (after ++ before) of
        Nothing -> Left ("No waypoint for instruction " ++ show instruction)
        Just offset ->
          let distance = offset + 1
              nextPosition = (position + distance) `mod` trackLength
              nextTotal = total + distance
          in nextTotal `seq` Right (nextPosition, nextTotal)
