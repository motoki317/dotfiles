noctalia.runStream("nvidia-smi --query-gpu=power.draw --format=csv,noheader,nounits --loop=3", function(line)
  local watts = tonumber(line)
  barWidget.setText(watts and string.format("%d W", math.round(watts)) or "")
end)
